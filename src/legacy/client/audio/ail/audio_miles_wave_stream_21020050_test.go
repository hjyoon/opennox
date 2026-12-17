//go:build !server

package ail

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestMilesMusicInputPosition_21020BE0(t *testing.T) {
	const blockBytes = 1024
	asset, _, _ := adpcmSeekWAV(t, 2, blockBytes, false)
	const payloadStart = 60
	for _, tc := range []struct {
		name       string
		payload    []byte
		firstBytes int
		predictors []int16
	}{
		{"buffered", bytes.Repeat(asset[payloadStart:], 85), 1216, []int16{1073, 1273}},
		{"in-memory", asset[payloadStart:], 192, []int16{73, 273}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := slices.Concat(asset[:payloadStart], tc.payload)
			binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
			binary.LittleEndian.PutUint32(data[56:], uint32(len(tc.payload)))
			path := filepath.Join(t.TempDir(), "chapter.wav")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			stream, err := openMilesWaveStream_2101FD40(&audioDriver{}, path, milesMusicMemory_43D779)
			if err != nil || stream == nil {
				t.Fatalf("open Miles WAV: %v", err)
			}
			t.Cleanup(func() { _ = stream.file.Close() })
			stream.setPosition_21020A10(512)
			if pos := stream.position_21020BE0(); pos != 0 {
				t.Fatalf("half-block seek = %d, want 0", pos)
			}
			stream.setPosition_21020A10(513)
			if pos := stream.position_21020BE0(); pos != blockBytes {
				t.Fatalf("seek = %d, want %d", pos, blockBytes)
			}
			var build [2 * milesMixFrames_2100E145]int32
			var scratch, pcm [len(build)]int16
			frames, done := stream.mixFragment(build[:], scratch[:])
			copyMilesMix16_2101D7EC(pcm[:], build[:])
			if done || frames != milesMixFrames_2100E145 || !slices.Equal(pcm[:2], tc.predictors) {
				t.Fatalf("first fragment = %v (%d frames), done=%v", pcm[:2], frames, done)
			}
			if pos := stream.position_21020BE0(); pos != tc.firstBytes || stream.nextByte <= int64(pos) {
				t.Fatalf("after first fragment = %d, want %d with input staged through %d", pos, tc.firstBytes, stream.nextByte)
			}
		})
	}
}

func TestMilesWaveStreamStartPauseAndSeek(t *testing.T) {
	for _, tc := range []struct {
		name     string
		frames   int
		inMemory bool
	}{
		{"in-memory", 4000, true},
		{"buffered", 130000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Match the test signal used with Miles 21020C70 and 21020CE0.
			const headerBytes = 44
			header, _ := pcmSeekWAV(t, 1, 22050, false)
			data := make([]byte, headerBytes+2*tc.frames)
			copy(data, header[:headerBytes])
			binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
			binary.LittleEndian.PutUint32(data[40:], uint32(2*tc.frames))
			for i := range tc.frames {
				binary.LittleEndian.PutUint16(data[headerBytes+2*i:], uint16(100+i%16000))
			}
			path := filepath.Join(t.TempDir(), "music.wav")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			handles.InitHigh()
			t.Cleanup(handles.Release)
			driver := Driver(handles.New())
			mixer := &waveOutMixer{}
			d := &audioDriver{h: driver, mixer: mixer}
			audioDrivers.Lock()
			audioDrivers.byHandle[driver] = d
			audioDrivers.Unlock()
			t.Cleanup(func() {
				audioDrivers.Lock()
				delete(audioDrivers.byHandle, driver)
				audioDrivers.Unlock()
			})
			stream := driver.OpenMusicStream(path)
			if stream == 0 {
				t.Fatal("could not open music stream")
			}
			t.Cleanup(func() { _ = stream.Close() })
			if stream.get().mixed.inMemory != tc.inMemory {
				t.Fatal("fixture selected the wrong Miles buffering mode")
			}
			const done, playing, paused = SampleStatusDone, SampleStatusPlaying, SampleStatusPaused
			check := func(stage string, status, position int) {
				t.Helper()
				if gotStatus, gotPos := stream.Status(), stream.Position(); gotStatus != status || gotPos != position {
					t.Fatalf("%s: status=%d position=%d, want %d and %d", stage, gotStatus, gotPos, status, position)
				}
			}
			mix := func() int16 {
				d.mu.Lock()
				defer d.mu.Unlock()
				mixer.mixDriverSlots_2100EEE0(d, nil)
				if !mixer.streamFragment.used {
					return 0
				}
				return mixer.streamFragment.pcm[0]
			}
			checkPCM := func(stage string, want int16) {
				t.Helper()
				if got := mix(); got != want {
					t.Fatalf("%s: first PCM = %d, want %d", stage, got, want)
				}
			}
			stream.Start()
			stream.Pause(true)
			check("paused before first fragment", done, 0)
			checkPCM("paused before first fragment", 0)
			stream.Pause(false)
			checkPCM("first fragment", 100)
			mix()
			mix()
			stream.Pause(true)
			check("paused active playback", paused, 1080)
			checkPCM("paused active playback", 0)
			stream.Pause(false)
			checkPCM("resumed playback", 640)
			stream.Start()
			check("start while playing", playing, 0)
			checkPCM("start while playing", 100)
			stream.Pause(true)
			stream.Start()
			checkPCM("start while paused", 100)

			stream.SetPosition(2048)
			stream.Start()
			if tc.inMemory {
				checkPCM("in-memory start after seek", 100)
			} else {
				checkPCM("buffered start after seek", 1124)
			}
			stream.Pause(true)
			stream.SetPosition(4096)
			wantStatus := done
			if tc.inMemory {
				wantStatus = paused
			}
			check("seek while paused", wantStatus, 4096)
			checkPCM("seek while paused", 0)
			stream.Pause(false)
			checkPCM("resume after seeking while paused", 2148)

			stream.SetPosition(tc.frames*2 - 360)
			mix()
			mix()
			check("natural end", done, tc.frames*2)
			stream.Pause(false)
			check("resume after natural end", done, tc.frames*2)
			checkPCM("resume after natural end", 0)
			stream.SetPosition(2048)
			if tc.inMemory {
				check("seek after natural end", done, 2048)
				checkPCM("seek after natural end", 0)
			} else {
				check("buffered seek after natural end", playing, 2048)
				checkPCM("buffered seek after natural end", 1124)
			}
			stream.Start()
			checkPCM("explicit replay", 100)
		})
	}
}

func TestMilesMP3StopsOnTheFragmentAfterTheEncodedEnd(t *testing.T) {
	data := mp3FrameWAV(t, 0)
	wav := openMP3FrameFixture(t, data)
	stream, err := newMilesMP3WaveStream(&audioDriver{}, wav)
	if err != nil {
		t.Fatal(err)
	}
	reference := openMP3FrameFixture(t, data)
	reference.dec.(*mp3FrameDecoder).dialog = new(milesMP3DialogState)
	want := readMP3FramePCM(t, reference)
	const mp3FrameSamples = 576 // The fixture is MPEG-2 Layer III, mono, 22,050 Hz.
	playedFrames := ((len(want)-mp3FrameSamples)/milesMixFrames_2100E145 + 1) * milesMixFrames_2100E145
	for offset := 0; offset < playedFrames; offset += milesMixFrames_2100E145 {
		var build [2 * milesMixFrames_2100E145]int32
		var scratch, pcm [len(build)]int16
		n, done := stream.mixFragment(build[:], scratch[:])
		if n != milesMixFrames_2100E145 || done {
			t.Fatalf("premature end at frame %d, mixed %d frames", offset, n)
		}
		copyMilesMix16_2101D7EC(pcm[:], build[:])
		for i, expected := range want[offset : offset+n] {
			if pcm[2*i] != expected || pcm[2*i+1] != expected {
				t.Fatalf("fragment at %d did not deliver decoded PCM in order", offset)
			}
		}
	}
	if pos := stream.position_21020BE0(); pos != stream.wave.length || len(stream.mp3.pending) == 0 {
		t.Fatalf("encoded position=%d of %d, pending PCM=%d", pos, stream.wave.length, len(stream.mp3.pending))
	}
	var build [2 * milesMixFrames_2100E145]int32
	var scratch [len(build)]int16
	if n, done := stream.mixFragment(build[:], scratch[:]); n != 0 || !done {
		t.Fatalf("encoded end mixed %d additional frames, done=%t", n, done)
	}
}

func TestMilesInMemoryMP3RestartKeepsDecodedPCM(t *testing.T) {
	data := mp3FrameWAV(t, 0)
	wav := openMP3FrameFixture(t, data)
	stream, err := newMilesMP3WaveStream(&audioDriver{}, wav)
	if err != nil || !stream.inMemory {
		t.Fatalf("open in-memory MP3 stream: %v", err)
	}
	reference := openMP3FrameFixture(t, data)
	reference.dec.(*mp3FrameDecoder).dialog = new(milesMP3DialogState)
	want := readMP3FramePCM(t, reference)
	const frames = milesMixFrames_2100E145
	checkNextFragment := func(offset int) {
		t.Helper()
		var build [2 * frames]int32
		var scratch, pcm [len(build)]int16
		if n, done := stream.mixFragment(build[:], scratch[:]); done || n != frames {
			t.Fatalf("mixed %d frames at offset %d, done=%t", n, offset, done)
		}
		copyMilesMix16_2101D7EC(pcm[:], build[:])
		for i, expected := range want[offset : offset+frames] {
			if pcm[2*i] != expected || pcm[2*i+1] != expected {
				t.Fatalf("interleaved sample %d of fragment at offset %d differs", 2*i, offset)
			}
		}
	}
	stream.setPosition_21020A10(512)
	if pos := stream.position_21020BE0(); pos != 512 {
		t.Fatalf("position before the sample is addressed = %d, want 512", pos)
	}
	checkNextFragment(0)
	stream.restart_21020C70()
	checkNextFragment(frames)
	if pos := stream.position_21020BE0(); pos != 0 {
		t.Fatalf("pending PCM moved the restarted encoded cursor to %d", pos)
	}
}

func TestMilesMP3InitialInputPosition_21020BE0(t *testing.T) {
	const payloadStart = 58
	asset := mp3FrameWAV(t, 0)
	payload := asset[payloadStart : payloadStart+int(binary.LittleEndian.Uint32(asset[payloadStart-4:]))]
	for _, tc := range []struct {
		name     string
		length   int
		position int
	}{
		{"in-memory", 73726, 13},
		{"first buffered length", 73728, 27776},
		{"buffered", 81920, 9025},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repeated := bytes.Repeat(payload, (tc.length+len(payload)-1)/len(payload))
			data := slices.Concat(asset[:payloadStart], repeated[:tc.length])
			binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
			binary.LittleEndian.PutUint32(data[payloadStart-4:], uint32(tc.length))
			wav := openMP3FrameFixture(t, data)
			stream, err := newMilesMP3WaveStream(&audioDriver{}, wav)
			if err != nil {
				t.Fatal(err)
			}
			if got := stream.position_21020BE0(); got != tc.position {
				t.Fatalf("initial position %d, want %d", got, tc.position)
			}
			var build [2 * milesMixFrames_2100E145]int32
			var scratch [len(build)]int16
			stream.mixFragment(build[:], scratch[:])
			header := mp3FrameHeader(payload)
			want := header.frameBytes(0) + header.padding()
			if got := stream.position_21020BE0(); got != want {
				t.Fatalf("position after first mixer fragment %d, want %d", got, want)
			}
		})
	}
}
