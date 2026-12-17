//go:build !server

package ail

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestMilesMP3SynthesisOriginal_22006F56(t *testing.T) {
	for _, tc := range []struct {
		channels int
		hash     string
	}{
		{1, "a59277f093c6a9792bc1a3f5974bfb920e889c7a6db69b47bcdcb851a83bba8b"},
		{2, "467dd005ad8f1eecd69fa73186cca46612b6e2b139240d53631f5823487e8e22"},
	} {
		t.Run(fmt.Sprintf("%d channels", tc.channels), func(t *testing.T) {
			// The reference runs the original ASI synthesis on this
			// spectrum at its native amplitude, twice our input.
			const granules = 13
			var state milesMP3SynthesisState
			var seed uint32 = 0x5bd02ef4
			var spectrum [2][mp3SpectralSamples]float32
			var pcm [2 * mp3SpectralSamples]int16
			output := make([]byte, 0, granules*tc.channels*mp3SpectralSamples*2)
			for g := range granules {
				gain := [4]float32{0x1p-25, 0x1p-22, 0x1p-28, 0x1p-19}[g%4]
				for ch := range tc.channels {
					for i := range spectrum[ch] {
						seed = seed*1664525 + 1013904223
						spectrum[ch][i] = float32(int32(seed>>12)-0x80000) * gain
					}
					if g%5 == 1 {
						clear(spectrum[ch][:])
					}
				}
				samples := pcm[:tc.channels*mp3SpectralSamples]
				state.synthesize(&spectrum[0], &spectrum[1], tc.channels, samples)
				for _, sample := range samples {
					output = binary.LittleEndian.AppendUint16(output, uint16(sample))
				}
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(output)); got != tc.hash {
				t.Fatalf("synthesized PCM hash = %s, want %s", got, tc.hash)
			}
		})
	}
}
