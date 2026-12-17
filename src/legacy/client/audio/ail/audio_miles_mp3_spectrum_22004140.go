//go:build !server

package ail

// The MPEG-2 24 kHz long-block boundary at 330 comes from ASI 22014D5C.
const mp3MPEG2BandIndex24kHz = 4

var milesMP3LongBandWidths24kHz = [23]uint8{
	6, 6, 6, 6, 6, 6, 8, 10, 12, 14, 16, 18, 22, 26, 32, 38, 46, 52, 64, 70, 76, 36, 0,
}

// The table used for Miles dequantization changes a gain boundary while the
// Huffman regions still follow the bitstream's band layout.
func (g *mp3Granule) dequantizationBands(header mp3FrameHeader, milesDialog bool) []uint8 {
	if milesDialog && header.bandRateIndex() == mp3MPEG2BandIndex24kHz && g.shortBands == 0 {
		return milesMP3LongBandWidths24kHz[:]
	}
	return g.bandWidths
}

// ASI 22011218 holds the normalization factor in double precision.
const milesMP3MidSideScale = 0.707106781

func milesMP3MidSide_22004DF5(left, right *[mp3SpectralSamples]float32) {
	for i, mid := range left {
		a, b := float64(mid), float64(right[i])
		left[i] = float32((a + b) * milesMP3MidSideScale)
		right[i] = float32((a - b) * milesMP3MidSideScale)
	}
}
