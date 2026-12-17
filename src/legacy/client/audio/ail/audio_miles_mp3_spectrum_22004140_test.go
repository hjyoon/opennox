//go:build !server

package ail

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestMilesMP3MidSideOriginal_22004DF5(t *testing.T) {
	// The digest covers both channels from the original non-intensity path.
	const cases = 32
	var fixture [cases * 2 * mp3SpectralSamples * 4]byte
	var seed uint32 = 0x45a9abe3
	var cursor int
	for range cases {
		var channels [2][mp3SpectralSamples]float32
		for ch := range channels {
			for i := range channels[ch] {
				seed = seed*1664525 + 1013904223
				channels[ch][i] = float32(int32(seed>>12)-0x80000) / (1 << 20)
			}
		}
		milesMP3MidSide_22004DF5(&channels[0], &channels[1])
		for ch := range channels {
			for _, v := range channels[ch] {
				binary.LittleEndian.PutUint32(fixture[cursor:], math.Float32bits(v))
				cursor += 4
			}
		}
	}
	const want = "3c79890d36cebb981fd87a5d9e76e9ef7fd918c67f994c468ea0324ed7472f05"
	if got := fmt.Sprintf("%x", sha256.Sum256(fixture[:])); got != want {
		t.Fatalf("mid/side digest = %s, want %s", got, want)
	}
}

func TestMilesMP3DequantizationKeeps24kHzGainBoundary(t *testing.T) {
	header := mp3FrameHeader{0xff, 0xf3, 0x04, 0xc0}
	granule := mp3Granule{bandWidths: mp3LongBandWidths[3][:], longBands: 22}
	var coefficients [mp3SpectralSamples]int16
	var scales [40]float32
	const start = 329
	for i := range 4 {
		coefficients[start+i] = 1
	}
	scales[17], scales[18] = 1, 0.5
	for _, tt := range []struct {
		name  string
		miles bool
		want  [4]float32
	}{
		{"original Miles", true, [4]float32{1, 0.5, 0.5, 0.5}},
		{"generic", false, [4]float32{1, 1, 1, 0.5}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var dst [mp3SpectralSamples]float32
			widths := granule.dequantizationBands(header, tt.miles)
			mp3Dequantize(&dst, &coefficients, widths, &scales, tt.miles)
			if got := [4]float32(dst[start:]); got != tt.want {
				t.Fatalf("24 kHz coefficients = %v, want %v", got, tt.want)
			}
		})
	}
}
