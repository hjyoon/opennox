//go:build !server

package ail

import "math"

// An escape adds up to 13 bits to magnitude 15. Generate all legal values,
// including the final 15 above the 8,192 entries initialized by Miles.
const milesMP3MagnitudeCount = (1 << 13) + 15

var milesMP3FourThirdsPowers = func() [milesMP3MagnitudeCount]float32 {
	var powers [milesMP3MagnitudeCount]float32
	for i := range powers {
		powers[i] = float32(math.Pow(float64(i), 4.0/3.0))
	}
	return powers
}()

// The original rounds the attenuation table to float32, then applies the
// global gain in an x87 register before saving the scaled band.
func milesMP3BandGains_220025F0(gainSteps int, factors []uint8, shift uint8, result *[40]float32) {
	// The synthesis window compensates for the half-amplitude spectrum.
	base := math.Exp2(float64(gainSteps) * 0.25)
	for i, factor := range factors {
		correction := float32(math.Exp2(-float64(int(factor)<<shift) * 0.25))
		result[i] = float32(base * float64(correction))
	}
}
