//go:build !server

package ail

import "math"

const (
	milesMP3SynthesisTaps = 16
	milesMP3SynthesisRows = mp3Subbands/2 + 1
	milesMP3PhaseMask     = milesMP3SynthesisTaps - 1
)

type milesMP3SynthesisChannel struct {
	history [2][milesMP3SynthesisRows][milesMP3SynthesisTaps]float32
	phase   int
}

type milesMP3SynthesisState [2]milesMP3SynthesisChannel

func (s *milesMP3SynthesisState) synthesize(left, right *[mp3SpectralSamples]float32, channels int, pcm []int16) {
	spectra := [2]*[mp3SpectralSamples]float32{left, right}
	for ch, spectrum := range spectra[:channels] {
		channel := &s[ch]
		for slot := range mp3SamplesPerSubband {
			phase := channel.phase
			// ASI 22006151 decrements the phase and switches banks together.
			bank := phase & 1
			milesMP3SynthesisDCT_22006F56(spectrum, slot, &channel.history[bank], &channel.history[bank^1], phase)
			milesMP3SynthesisPCM_220078D6(&channel.history[bank], phase, pcm[slot*mp3Subbands*channels+ch:], channels)
			channel.phase = (phase - 1) & milesMP3PhaseMask
		}
	}
}

// The reflected order pairs each butterfly's operands half a block apart.
var milesMP3FoldOrder = [16]int{0, 1, 3, 2, 7, 6, 4, 5, 15, 14, 12, 13, 8, 9, 11, 10}

var milesMP3DCTCosine = func() [mp3Subbands]float64 {
	var table [mp3Subbands]float64
	for i := 1; i < len(table); i++ {
		table[i] = float64(float32(2 * math.Cos(float64(i)*math.Pi/64)))
	}
	return table
}()

// The first four butterfly stages store their outputs as float32.
func milesMP3SynthesisDCT_22006F56(spectrum *[mp3SpectralSamples]float32, slot int, front, back *[milesMP3SynthesisRows][milesMP3SynthesisTaps]float32, phase int) {
	var even, odd [16]float32
	for i, subband := range milesMP3FoldOrder {
		a := float64(spectrum[subband*mp3SamplesPerSubband+slot])
		b := float64(spectrum[(mp3Subbands-1-subband)*mp3SamplesPerSubband+slot])
		even[i] = float32(a + b)
		odd[i] = float32((a - b) * milesMP3DCTCosine[2*subband+1])
	}

	milesMP3DCTButterflies(&even)
	milesMP3DCTButterflies(&odd)
	// Keep the last stage's stores separate from the final row combinations.
	// Some pairs feed the next operation directly at register precision.
	evenSum, evenDiff := milesMP3DCTPairs(&even)
	var evenStage [16]float64
	evenStage[0] = float64(float32(-2 * evenSum[0]))
	evenStage[1] = float64(float32(evenDiff[0]))
	evenStage[2] = float64(float32(evenSum[1]))
	evenStage[3] = float64(float32(evenDiff[1] - evenSum[1]))
	evenStage[4] = float64(float32(evenSum[2]))
	evenStage[5] = float64(float32(evenDiff[2] + evenSum[2]))
	evenStage[6] = float64(float32(evenSum[3]))
	evenStage[7] = float64(float32(evenDiff[3] - evenStage[5]))
	evenStage[8] = float64(float32(evenSum[4]))
	evenStage[9] = float64(float32(evenDiff[4]))
	evenStage[10] = float64(float32(evenSum[5]))
	evenStage[11] = float64(float32(evenSum[4] + evenDiff[4] + evenDiff[5]))
	evenStage[12] = float64(float32(evenSum[6]))
	evenStage[13] = float64(float32(evenDiff[6] + evenStage[12] - evenStage[8] - evenStage[9]))
	evenStage[14] = float64(float32(evenSum[7] - evenStage[8] - evenStage[10]))
	evenStage[15] = float64(float32(evenDiff[7] - evenStage[11]))

	oddSum, oddDiff := milesMP3DCTPairs(&odd)
	var oddStage [16]float64
	oddStage[0] = float64(float32(oddSum[0]))
	oddStage[1] = float64(float32(oddDiff[0]))
	oddStage[2] = float64(float32(oddSum[1]))
	oddStage[3] = float64(float32(oddDiff[1]))
	oddStage[4] = float64(float32(oddSum[2] + oddStage[0]))
	oddStage[5] = float64(float32(oddDiff[2] + oddStage[1]))
	oddStage[6] = float64(float32(oddSum[3] + oddStage[0] + oddStage[2]))
	oddStage[7] = float64(float32(oddDiff[3] + oddStage[0] + oddStage[1] + oddStage[3]))
	oddStage[8] = float64(float32(oddSum[4]))
	oddStage[9] = float64(float32(oddDiff[4]))
	oddStage[10] = float64(float32(oddSum[5] + oddStage[8]))
	oddStage[11] = float64(float32(oddDiff[5] + oddStage[8] + oddStage[9]))
	oddStage[12] = float64(float32(oddSum[6] - oddStage[4]))
	oddStage[13] = float64(float32(oddDiff[6] + oddStage[12] - oddStage[5]))
	oddStage[14] = float64(float32(oddSum[7] - oddStage[6]))
	oddStage[15] = float64(float32(oddDiff[7] - oddStage[7]))

	frontRows := [16]float64{
		evenStage[1], oddStage[1] - oddStage[14], evenStage[9] - evenStage[14], oddStage[10] + oddStage[9] - oddStage[1] - oddStage[6],
		evenStage[5] - evenStage[6], oddStage[2] + oddStage[4] + oddStage[5] - oddStage[9] - oddStage[10], evenStage[13] - evenStage[10], oddStage[13] - oddStage[2],
		evenStage[3], oddStage[3] - oddStage[13], evenStage[11] - evenStage[8] - evenStage[9] - evenStage[13], oddStage[11] - oddStage[3] - oddStage[4] - oddStage[5],
		evenStage[7], oddStage[7] - oddStage[11], evenStage[15], oddStage[15],
	}
	backRows := [17]float64{
		-evenStage[1], -oddStage[14], -evenStage[14], oddStage[10] - oddStage[6],
		evenStage[4] - evenStage[6], oddStage[2] + oddStage[4] - oddStage[10], evenStage[12] - evenStage[8] - evenStage[10], oddStage[12] - oddStage[2],
		-evenStage[2], -oddStage[12], evenStage[8] - evenStage[12], oddStage[8] - oddStage[4],
		-evenStage[4], oddStage[0] - oddStage[8], -evenStage[8], -oddStage[0], evenStage[0],
	}
	for i, x := range frontRows {
		front[i][phase] = float32(x)
	}
	for i, x := range backRows {
		back[i][phase] = float32(x)
	}
}

func milesMP3DCTButterflies(values *[16]float32) {
	for half := len(values) / 2; half >= 2; half /= 2 {
		for start := 0; start < len(values); start += 2 * half {
			for i := range half {
				lo, hi := start+i, start+half+i
				a, b := float64(values[lo]), float64(values[hi])
				twiddle := (2*milesMP3FoldOrder[i] + 1) * len(values) / half
				values[lo] = float32(a + b)
				values[hi] = float32((a - b) * milesMP3DCTCosine[twiddle])
			}
		}
	}
}

func milesMP3DCTPairs(values *[16]float32) (sum, diff [8]float64) {
	for i := range sum {
		a, b := float64(values[2*i]), float64(values[2*i+1])
		sum[i] = a + b
		diff[i] = (a - b) * milesMP3DCTCosine[16]
	}
	return sum, diff
}

var milesMP3Window = func() [milesMP3SynthesisRows][milesMP3SynthesisTaps]float64 {
	var table [milesMP3SynthesisRows][milesMP3SynthesisTaps]float64
	makeCoefficient := func(tap float32) float64 {
		// ASI 22002183 scales each float32 coefficient from its nine-place
		// decimal table. Carry our half-amplitude spectrum in the weight.
		coefficient := float32(math.Round(float64(tap)*(1e9/65536)) / 1e9)
		return 2 * float64(float32(float64(coefficient)*16383.5))
	}
	first := [16]float32{0, -29, 213, -459, 2037, -5153, 6574, -37489, 75038, 37489, 6574, 5153, 2037, 459, 213, 29}
	center := [16]float32{-5, -104, 146, -1567, -45, -9727, -9975, -64019, 64019, 9975, 9727, 45, 1567, -146, 104, 5}
	for i := range first {
		table[0][i] = makeCoefficient(first[i])
		table[16][i] = makeCoefficient(center[i])
	}
	for row, weights := range mp3SynthesisWindow {
		for i := range 8 {
			table[row+1][i] = makeCoefficient(weights[2*i])
			table[row+1][15-i] = makeCoefficient(weights[2*i+1])
		}
	}
	return table
}()

func milesMP3SynthesisPCM_220078D6(history *[milesMP3SynthesisRows][milesMP3SynthesisTaps]float32, phase int, dst []int16, stride int) {
	// Rounding each product before the add keeps the scalar accumulator
	// independent of whether the host can fuse multiply-add instructions.
	for i := range mp3Subbands / 2 {
		row, window := &history[i], &milesMP3Window[i]
		var a, b float64
		for tap := 0; tap < len(row); tap += 2 {
			a += float64(float64(row[tap]) * window[(tap-phase)&milesMP3PhaseMask])
			b += float64(float64(row[tap+1]) * window[(tap+1-phase)&milesMP3PhaseMask])
		}
		dst[i*stride] = milesMP3QuantizePCM_22007992(a + b)
	}

	// The central sample uses every other tap, staggered between the banks.
	parity := phase & 1
	var a, b float64
	for tap := parity ^ 1; tap < milesMP3SynthesisTaps; tap += 4 {
		a += float64(float64(history[16][tap]) * milesMP3Window[16][(tap-phase)&milesMP3PhaseMask])
		b += float64(float64(history[16][tap+2]) * milesMP3Window[16][(tap+2-phase)&milesMP3PhaseMask])
	}
	dst[16*stride] = milesMP3QuantizePCM_22007992(a + b)

	// The second half of the slot reflects the first sixteen filter rows.
	for i := 15; i > 0; i-- {
		row, window := &history[i], &milesMP3Window[i]
		var a, b float64
		for tap := 0; tap < len(row); tap += 2 {
			a += float64(float64(row[tap]) * window[(phase+15-tap)&milesMP3PhaseMask])
			b += float64(float64(row[tap+1]) * window[(phase+14-tap)&milesMP3PhaseMask])
		}
		if parity != 0 {
			a, b = b, a
		}
		dst[(32-i)*stride] = milesMP3QuantizePCM_22007992(a - b)
	}
}

func milesMP3QuantizePCM_22007992(sample float64) int16 {
	return int16(min(32767, max(-32768, math.RoundToEven(sample))))
}
