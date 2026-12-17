//go:build !server

package ail

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestMilesMP3PowerTableOriginal_22002532(t *testing.T) {
	const count = 1 << 13
	var raw [count * 4]byte
	for i, v := range milesMP3FourThirdsPowers[:count] {
		binary.LittleEndian.PutUint32(raw[4*i:], math.Float32bits(v))
	}
	const want = "60b7347dff798930b6021357b9c7027234dd3455fac545aa02ff01eb4663a880"
	if got := fmt.Sprintf("%x", sha256.Sum256(raw[:])); got != want {
		t.Fatalf("inverse quantization table digest = %s, want %s", got, want)
	}
}

func TestMilesMP3RequantizationOriginal_220025F0(t *testing.T) {
	// Run the original 22,050 Hz long and short coefficient paths with raw
	// scalefactors, both scalefactor steps, and separate short-window gains.
	tests := []struct {
		name string
		want string
	}{
		{"long", "7f868faa5a0a778e83ee97717e5e3a8c9b98b1cabee8cacadbed01ca13075447"},
		{"short", "a5df15e1fc60662fd31f2e04b8f4271ca08944177790777bfc46293cb8c209eb"},
	}
	// The shared side-info tables index MPEG-2 22,050 Hz at 2.
	const bandRate = 2
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var seed uint32 = 0xc85ee4b1
			const cases = 28
			var fixture [cases * mp3SpectralSamples * 4]byte
			var cursor int
			for i := range cases {
				gainSteps := 94 + i*6 + (i/2)%4 - 214
				shift := uint8(1 + i%2)
				var factors [40]uint8
				widths := mp3LongBandWidths[bandRate][:]
				if tc.name == "short" {
					widths = mp3ShortBandWidths[bandRate][:]
					subblockGain := [3]int{i % 3, (i*3 + 1) % 8, (i + 3) % 8}
					for band := range len(widths) - 1 {
						w := band % 3
						factors[band] = uint8((3*(band/3)+5*w+i)%17 + subblockGain[w]<<(3-shift))
					}
				} else {
					for band := range len(widths) - 1 {
						factors[band] = uint8((3*band + i) % 11)
					}
				}
				var scale [40]float32
				milesMP3BandGains_220025F0(gainSteps, factors[:len(widths)-1], shift, &scale)
				for band, width := range widths {
					for range width {
						seed = seed*1664525 + 1013904223
						magnitude := max(1, (seed>>13)&8191)
						v := milesMP3FourThirdsPowers[magnitude] * scale[band]
						if seed>>12&1 != 0 {
							v = -v
						}
						binary.LittleEndian.PutUint32(fixture[cursor:], math.Float32bits(v))
						cursor += 4
					}
				}
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(fixture[:])); got != tc.want {
				t.Fatalf("inverse quantization digest = %s, want %s", got, tc.want)
			}
		})
	}
}
