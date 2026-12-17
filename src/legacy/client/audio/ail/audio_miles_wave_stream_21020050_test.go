//go:build !server

package ail

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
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

func TestMilesMP3StopsOnTheFragmentAfterTheEncodedEnd(t *testing.T) {
	data := mp3FrameWAV(t, 0)
	wav := openMP3FrameFixture(t, data)
	stream, err := newMilesMP3WaveStream(&audioDriver{}, wav)
	if err != nil {
		t.Fatal(err)
	}
	reference := openMP3FrameFixture(t, data)
	reference.dec.(*mp3FrameDecoder).dialogSynthesis = new(milesMP3SynthesisState)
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
