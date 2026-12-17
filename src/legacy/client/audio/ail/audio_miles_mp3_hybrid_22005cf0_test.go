//go:build !server

package ail

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestMilesMP3HybridOriginalKernels(t *testing.T) {
	// Reference digests from executing the original x87 long and short kernels
	// with both subband parities. The first 18 cases are unit-coefficient inputs.
	names := [4]string{"long", "start", "short", "stop"}
	want := [4]string{
		"28441468b1e6191832d76f31ac4449a7d5e261739f06053eed77dc2e394ed196",
		"94e5525e0eaad7e43e0a78d11b89d73d5db43e74d84e9449558f8fc4b659f342",
		"fc0d9c1d924c1137bc21d889e701cceb40580b5e95701cf251959c330af609f6",
		"d008ddcedf1b76dec004037d902f54cf6274c44503561d09dc1b70f2bb3d8368",
	}
	var seed uint32 = 0xdd49f78c
	for blockType, name := range names {
		t.Run(name, func(t *testing.T) {
			const cases = 160
			var fixture [cases * 36 * 4]byte
			var cursor int
			for i := range cases {
				sample := func(index int) float32 {
					seed = seed*1664525 + 1013904223
					if i < 18 {
						if index == i {
							return 1
						}
						return 0
					}
					return float32(int32(seed>>12)-0x80000) / (1 << 22)
				}
				var block, history [18]float32
				for j := range block {
					index := j
					if blockType == mp3ShortBlock {
						index = 3*(j%6) + j/6
					}
					block[index] = sample(j)
				}
				for j := range history {
					history[j] = sample(j+18) / 2
				}
				if blockType == mp3ShortBlock {
					milesMP3InverseShort_22006A59(&block, &history, i&1 != 0)
				} else {
					milesMP3InverseLong_22006220(&block, &history, &milesMP3HybridWindows[blockType], i&1 != 0)
				}
				for _, values := range [2][18]float32{block, history} {
					for _, v := range values {
						binary.LittleEndian.PutUint32(fixture[cursor:], math.Float32bits(v))
						cursor += 4
					}
				}
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(fixture[:])); got != want[blockType] {
				t.Fatalf("inverse transform and overlap digest = %s, want %s", got, want[blockType])
			}
		})
	}
}

func TestMilesMP3AntialiasOriginal_22005110(t *testing.T) {
	want := [4]string{
		"5fc5bf4243af78b6aff0ee55e16f0a9506392d83c02fca4e600210179f6e2a22",
		"a9a612781418970280f6a416ad418cc32d219b495738e5081345fbe439cde8a1",
		"30cc329356b1f94bacdf675e388f967eff6037ff8a46240dc909663a86838ed9",
		"8e445f69119894697a4f41a810e366f6413369fbb31c8000e512d329925609a1",
	}
	for blockType, digest := range want {
		var seed uint32 = 0xd4b17f63 + uint32(blockType)
		const cases = 12
		var fixture [cases * mp3SpectralSamples * 4]byte
		var cursor int
		for range cases {
			var spectrum [mp3SpectralSamples]float32
			for i := range spectrum {
				seed = seed*1664525 + 1013904223
				spectrum[i] = float32(int32(seed>>12)-0x80000) / (1 << 20)
			}
			milesMP3Antialias_22005110(&spectrum, uint8(blockType))
			for _, v := range spectrum {
				binary.LittleEndian.PutUint32(fixture[cursor:], math.Float32bits(v))
				cursor += 4
			}
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(fixture[:])); got != digest {
			t.Errorf("block type %d antialias digest = %s, want %s", blockType, got, digest)
		}
	}
}

func TestMilesMP3HybridKeepsUninvertedTail_22005FC9(t *testing.T) {
	var spectrum [mp3SpectralSamples]float32
	var overlap milesMP3HybridOverlap
	// Subband 3 is odd and outside the current granule's coded range.
	const band = 3
	start := band * mp3SamplesPerSubband
	spectrum[start] = 3
	overlap[band][0], overlap[band][1] = 0.25, 0.5
	want := overlap[band]
	overlap.transform(&spectrum, 0, 0, 2)
	if got := *(*[mp3SamplesPerSubband]float32)(spectrum[start:]); got != want {
		t.Fatalf("inactive subband tail = %v, want %v", got, want)
	}
	if got := overlap[band]; got != ([mp3SamplesPerSubband]float32{}) {
		t.Fatalf("inactive subband retained overlap %v after draining", got)
	}
}
