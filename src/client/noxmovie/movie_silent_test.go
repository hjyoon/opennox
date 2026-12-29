//go:build !server

package noxmovie

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	libseat "github.com/opennox/libs/client/seat"
	"github.com/opennox/vqa-decode/movies"

	"github.com/opennox/opennox/v1/client/seat/headless"
)

type silentMovieInput struct {
	*bytes.Reader
	closes int
}

func (f *silentMovieInput) Close() error {
	f.closes++
	return nil
}

func makeSilentMovie(t *testing.T, fps uint16, frameCount uint16) *silentMovieInput {
	t.Helper()
	writeChunk := func(dst *bytes.Buffer, name string, payload []byte) {
		dst.WriteString(name)
		dst.Write(binary.BigEndian.AppendUint32(nil, uint32(len(payload))))
		dst.Write(payload)
	}
	header := movies.VqaHeader{
		Id: [8]byte{'W', 'V', 'Q', 'A', 'V', 'Q', 'H', 'D'}, Version: 2, VideoFlags: 0x1C,
		FramesCount: frameCount, SizeX: 4, SizeY: 4, BlockSizeX: 4, BlockSizeY: 4, Fps: fps,
	}
	var body bytes.Buffer
	if err := binary.Write(&body, binary.LittleEndian, header); err != nil {
		t.Fatal(err)
	}
	binary.BigEndian.PutUint32(body.Bytes()[8:12], uint32(body.Len()-12))

	var frames bytes.Buffer
	var index []byte
	firstFrame := 8 + body.Len() + 8 + int(frameCount)*4
	for range frameCount {
		index = binary.LittleEndian.AppendUint32(index, uint32((firstFrame+frames.Len())/2))
		var frame bytes.Buffer
		writeChunk(&frame, "CBF0", bytes.Repeat([]byte{0x1F, 0x00}, 16))
		writeChunk(&frame, "VPTR", []byte{0x00, 0x60})
		writeChunk(&frames, "VQFR", frame.Bytes())
	}
	writeChunk(&body, "FINF", index)
	body.Write(frames.Bytes())
	var file bytes.Buffer
	writeChunk(&file, "FORM", body.Bytes())
	return &silentMovieInput{Reader: bytes.NewReader(file.Bytes())}
}

type interruptSilentMovieSeat struct {
	*headless.Seat
}

func (s interruptSilentMovieSeat) Present() {
	s.Seat.Present()
	s.QueueInput(&libseat.KeyboardEvent{Key: keybind.KeyEsc, Pressed: true})
}

func TestSilentMoviePlayback(t *testing.T) {
	for _, tc := range []struct {
		name       string
		fps        uint16
		closeFirst bool
		interrupt  bool
		wantFrames uint64
		minElapsed time.Duration
		maxElapsed time.Duration
	}{
		{"natural completion", 20, false, false, 3, 150 * time.Millisecond, 3 * time.Second},
		{"input between frames", 1, false, true, 1, 0, 750 * time.Millisecond},
		{"window closed before playback", 20, true, false, 0, 0, 750 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := makeSilentMovie(t, tc.fps, 3)
			screen := headless.New(image.Pt(16, 16))
			var seat libseat.Seat = screen
			if tc.interrupt {
				seat = interruptSilentMovieSeat{screen}
			}
			var restoredInput int
			seat.OnInput(func(libseat.InputEvent) { restoredInput++ })
			player, err := NewPlayerWithHandle(file, seat, 0)
			if err != nil {
				t.Fatal(err)
			}
			if tc.closeFirst {
				screen.QueueInput(libseat.WindowClosed)
			}
			start := time.Now()
			player.Start()
			player.Play()
			elapsed := time.Since(start)
			player.Close()

			if frames := screen.PresentCount(); frames != tc.wantFrames {
				t.Errorf("presented %d frames, want %d", frames, tc.wantFrames)
			}
			if elapsed < tc.minElapsed || elapsed > tc.maxElapsed {
				t.Errorf("playback took %s, want %s to %s", elapsed, tc.minElapsed, tc.maxElapsed)
			}
			if file.closes != 1 || player.audioSrc != 0 || len(player.audioBuffers) != 0 {
				t.Error("silent playback must close the file once and allocate no audio resources")
			}
			screen.QueueInput(&libseat.KeyboardEvent{Key: keybind.KeyEsc, Pressed: true})
			seat.InputTick()
			if restoredInput != 1 {
				t.Errorf("restored input handler ran %d times, want once", restoredInput)
			}
		})
	}
}

func TestMovieRejectsZeroFrameRate(t *testing.T) {
	file := makeSilentMovie(t, 0, 1)
	screen := headless.New(image.Pt(16, 16))
	if player, err := NewPlayerWithHandle(file, screen, 0); err == nil {
		player.Close()
		t.Fatal("accepted a movie without a frame rate")
	}
}
