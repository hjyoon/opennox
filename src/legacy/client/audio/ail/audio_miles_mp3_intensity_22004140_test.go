//go:build !server

package ail

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"path/filepath"
	"testing"
)

func TestMilesIntensitySpectralOriginal_22004140(t *testing.T) {
	// The original outputs were converted from its per-window coefficient
	// order back to Huffman order before hashing.
	want := [2][3]string{
		{
			"6da74d49606c4f3c1521ff8c58e972a12970c6e40004a5f0a2db162e565ed0d0",
			"7a856f0eb17905c64702c672adf8e1226bb56b7701b10e3a275880500ef6dd7f",
			"92460002696a9bac18df7283815df1d040feb43eb3cbdbf605e02f6bc865e384",
		},
		{
			"1a4ac97407860e8fdaef2e81d60982902ba347186605d727ddeee99b4ea662aa",
			"7cb6fc16a040070ac6f3cca977e7ef279aa6edcef4ba8875297c22104ee4ea8f",
			"e00ad2d578267f347c4bb4e108d319f3e0cc43171d5431326798cb1a831bee5f",
		},
	}
	var hashes [2][3]hash.Hash
	for version := range hashes {
		for layout := range hashes[version] {
			hashes[version][layout] = sha256.New()
		}
	}
	var seed uint32 = 0xa957e243
	sample := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(int32(seed>>10)-0x200000) / (1 << 22)
	}
	for version, versionByte := range [2]byte{0xf3, 0xfb} {
		for rate := range 3 {
			for _, modeExt := range [2]byte{0x10, 0x30} {
				header := mp3FrameHeader{0xff, versionByte, byte(rate << 2), 0x40 | modeExt}
				for layout := range hashes[version] {
					for trial := range 8 {
						p, g, left, right := milesIntensitySpectralFixture(header, layout, trial, sample)
						scale := uint16(0)
						if version == 0 {
							scale = uint16(trial & 1)
						}
						milesMP3IntensityStereo_22004140(&left, &right, header, &g, &p, scale)

						var raw [2 * mp3SpectralSamples * 4]byte
						index := 0
						for _, channel := range [2]*[mp3SpectralSamples]float32{&left, &right} {
							for _, v := range channel {
								binary.LittleEndian.PutUint32(raw[index:], math.Float32bits(v))
								index += 4
							}
						}
						_, _ = hashes[version][layout].Write(raw[:])
					}
				}
			}
		}
	}
	for version, blockHashes := range hashes {
		for layout, sum := range blockHashes {
			if got := fmt.Sprintf("%x", sum.Sum(nil)); got != want[version][layout] {
				t.Errorf("MPEG-%d layout %d = %s, want %s", 2-version, layout, got, want[version][layout])
			}
		}
	}
}

func milesIntensitySpectralFixture(header mp3FrameHeader, layout, trial int, sample func() float32) (milesMP3IntensityPositions, mp3Granule, [mp3SpectralSamples]float32, [mp3SpectralSamples]float32) {
	var p milesMP3IntensityPositions
	size := 32
	if header.granuleCount() == 2 {
		size = 8
	}
	for band := range p.long {
		p.long[band] = uint8((3*band + trial) % size)
	}
	for window := range p.short {
		for band := range p.short[window] {
			p.short[window][band] = uint8((3*band + 44*window + trial) % size)
		}
	}

	var g mp3Granule
	var left, right [mp3SpectralSamples]float32
	for i := range left {
		left[i] = sample()
	}
	rate := header.bandRateIndex() - 1
	if layout == 0 {
		long := &mp3LongBandWidths[rate]
		if header.bandRateIndex() == mp3MPEG2BandIndex24kHz {
			long = &milesMP3LongBandWidths24kHz
		}
		cutoffs := [8]int{-1, 0, -1, 0, 575, 23, 1, 112}
		for _, width := range long[:8] {
			cutoffs[2] += int(width)
		}
		for _, width := range long[:20] {
			cutoffs[3] += int(width)
		}
		cutoff := cutoffs[trial]
		if cutoff >= 0 {
			right[cutoff] = sample()
		}
		if cutoff > 0 {
			right[cutoff/2] = sample()
		}
		return p, g, left, right
	}

	g.blockType, g.shortBands = mp3ShortBlock, 39
	first := 0
	if layout == 2 {
		first = 3
		g.mixedBlock = 1
		if trial == 1 || trial == 7 {
			right[trial*3] = sample()
		}
	}
	cutoffs := [8][3]int{
		{-1, -1, -1}, {0, 5, 7}, {5, 1, 11}, {11, 12, 10},
		{2, 8, 10}, {-1, 11, -1}, {7, 7, 7}, {-1, -1, -1},
	}
	widths := &mp3ShortBandWidths[rate]
	for window, band := range cutoffs[trial] {
		if band < first {
			continue
		}
		width := int(widths[3*band])
		start := window * width
		for _, preceding := range widths[:3*band] {
			start += int(preceding)
		}
		if trial&1 != 0 {
			start += width - 1
		}
		right[start] = sample()
	}
	return p, g, left, right
}

func TestMilesIntensityUsesEarlierPositionsAfterBlockChange(t *testing.T) {
	// Eight synthetic 22.05 kHz frames with differing left and right block
	// types, MPEG-2 intensity and M/S flags, and no reservoir lookback.
	wav, err := openWav(filepath.Join("testdata", "miles-intensity-stereo.wav"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := newMilesMP3WaveStream(&audioDriver{}, wav)
	if err != nil {
		wav.Close()
		t.Fatal(err)
	}
	t.Cleanup(stream.close)

	const wantSamples = 8 * 2 * mp3SpectralSamples
	var decoded [wantSamples * 2]byte
	var pcm [2 * mp3SpectralSamples]int16
	count := 0
	for {
		n, more := stream.mp3.Decode(pcm[:])
		if count+n > wantSamples || n == 0 && more {
			t.Fatalf("unexpected MP3 progress, %d samples after %d", n, count)
		}
		for i, value := range pcm[:n] {
			binary.LittleEndian.PutUint16(decoded[2*(count+i):], uint16(value))
		}
		count += n
		if !more {
			break
		}
	}
	if count != wantSamples {
		t.Fatalf("decoded samples = %d, want %d", count, wantSamples)
	}
	const want = "7fbed97c90ea6acac455779057fda97d2640b394b608f507f4b4a4aa58134e5d"
	if got := fmt.Sprintf("%x", sha256.Sum256(decoded[:])); got != want {
		t.Fatalf("Miles intensity PCM hash = %s, want %s", got, want)
	}
}
