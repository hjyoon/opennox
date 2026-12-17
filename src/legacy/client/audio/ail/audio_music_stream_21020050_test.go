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
			stream, err := openMilesMusicStream_2101FD40(&audioDriver{}, path)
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
			if pos := stream.position_21020BE0(); pos != tc.firstBytes || stream.nextByte <= pos {
				t.Fatalf("after first fragment = %d, want %d with input staged through %d", pos, tc.firstBytes, stream.nextByte)
			}
		})
	}
}
