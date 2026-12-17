//go:build !server

package ail

import "math"

const milesMP3IntensityOff = 7

type milesMP3IntensityPositions struct {
	long  [22]uint8
	short [3][13]uint8
}

// Miles keeps the long and short positions separately for each granule.
// A block change only updates the positions present in the current block.
func (p *milesMP3IntensityPositions) set(g *mp3Granule, factors *[39]uint8, count int) {
	long := int(g.longBands)
	count = min(count, long+int(g.shortBands))
	copy(p.long[:], factors[:min(long, count)])
	first := 13 - int(g.shortBands)/3
	for i := long; i < count; i++ {
		slot := i - long
		p.short[slot%3][first+slot/3] = factors[i]
	}
}

var milesMP3IntensityMPEG1 = func() [7][2]float64 {
	var gains [7][2]float64
	// ASI 22004BC1 rounds the tangent before dividing the two gains.
	const phase = 0.2617993877991492
	for pos := range gains {
		tangent := float64(float32(math.Tan(float64(pos) * phase)))
		sum := 1 + tangent
		gains[pos] = [2]float64{tangent / sum, 1 / sum}
	}
	return gains
}()

var milesMP3IntensityMPEG2 = func() [2][32][2]float64 {
	var gains [2][32][2]float64
	// ASI 220041D9 stores the attenuation base in single precision.
	bases := [2]float64{float64(float32(0.8408964152537145)), float64(float32(0.7071067811865476))}
	for scale, base := range bases {
		for pos := range gains[scale] {
			gain := float64(float32(math.Pow(base, float64((pos+1)/2))))
			gains[scale][pos] = [2]float64{1, gain}
			if pos&1 != 0 {
				gains[scale][pos] = [2]float64{gain, 1}
			}
		}
	}
	return gains
}()

// The intensity map is indexed by Huffman coefficient, before either channel
// is reordered for the short-block transform.
func milesMP3IntensityStereo_22004140(left, right *[mp3SpectralSamples]float32, header mp3FrameHeader, granule *mp3Granule, positions *milesMP3IntensityPositions, scale uint16) {
	var bands [mp3SpectralSamples]uint8
	for i := range bands {
		bands[i] = milesMP3IntensityOff
	}

	rate := header.bandRateIndex() - 1
	mixed := granule.mixedBlock != 0 && granule.shortBands != 0
	applyLong := granule.shortBands == 0
	if granule.shortBands != 0 {
		widths := &mp3ShortBandWidths[rate]
		shortActive := milesMP3IntensityShort(&bands, right, widths, &positions.short, mixed)
		applyLong = mixed && !shortActive
	}
	if applyLong {
		widths := &mp3LongBandWidths[rate]
		if header.bandRateIndex() == mp3MPEG2BandIndex24kHz {
			widths = &milesMP3LongBandWidths24kHz
		}
		milesMP3IntensityLong(&bands, right, widths, &positions.long, mixed)
	}

	gains := milesMP3IntensityMPEG2[scale][:]
	if header.granuleCount() == 2 {
		gains = milesMP3IntensityMPEG1[:]
	}
	midSide := header.midSideStereo()
	for i, pos := range bands {
		l, r := float64(left[i]), float64(right[i])
		switch {
		case pos != milesMP3IntensityOff && int(pos) < len(gains):
			left[i] = float32(l * gains[pos][0])
			right[i] = float32(l * gains[pos][1])
		case midSide:
			left[i] = float32((l + r) * milesMP3MidSideScale)
			right[i] = float32((l - r) * milesMP3MidSideScale)
		}
	}
}

func milesMP3IntensityLong(bands *[mp3SpectralSamples]uint8, right *[mp3SpectralSamples]float32, widths *[23]uint8, positions *[22]uint8, mixed bool) {
	limit, minimumLast := 21, 0
	occupied := right[:]
	if mixed {
		limit, minimumLast = 8, -1
		occupied = occupied[:3*mp3SamplesPerSubband]
	}
	last := max(minimumLast, milesMP3LastIntensityCoefficient(occupied))
	start := 0
	for band, width := range widths[:limit] {
		end := start + int(width)
		if start > last {
			for i := start; i < end; i++ {
				bands[i] = positions[band]
			}
		}
		start = end
	}
	if !mixed {
		position := bands[start-int(widths[limit-1])]
		for i := start; i < len(bands); i++ {
			bands[i] = position
		}
	}
}

func milesMP3IntensityShort(bands *[mp3SpectralSamples]uint8, right *[mp3SpectralSamples]float32, widths *[40]uint8, positions *[3][13]uint8, mixed bool) bool {
	var offsets [13]int
	offset := 0
	for band := range offsets {
		offsets[band] = offset
		offset += 3 * int(widths[3*band])
	}
	first := 0
	if mixed {
		first = 3
	}
	active := false
	const lastBand = 12
	for window := range positions {
		// A nonzero right-channel coefficient reserves its whole band.
		last := first - 1
		for band := len(offsets) - 1; band >= first; band-- {
			width := int(widths[3*band])
			start := offsets[band] + window*width
			if milesMP3LastIntensityCoefficient(right[start:start+width]) >= 0 {
				last = band
				active = true
				break
			}
		}
		for band := last + 1; band < lastBand; band++ {
			width := int(widths[3*band])
			start := offsets[band] + window*width
			for i := start; i < start+width; i++ {
				bands[i] = positions[window][band]
			}
		}
		// ASI 2200495C uses band 11's start for both spans. The final
		// width can overwrite positions written by an earlier window.
		start := offsets[lastBand-1]
		position := bands[start+window*int(widths[3*(lastBand-1)])]
		width := int(widths[3*lastBand])
		start += window * width
		for i := start; i < start+width; i++ {
			bands[i] = position
		}
	}
	return active
}

func milesMP3LastIntensityCoefficient(coefficients []float32) int {
	for i := len(coefficients) - 1; i >= 0; i-- {
		if v := coefficients[i]; v != 0 && v == v {
			return i
		}
	}
	return -1
}
