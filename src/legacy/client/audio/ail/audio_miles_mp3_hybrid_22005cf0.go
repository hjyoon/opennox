//go:build !server

package ail

import "math"

type milesMP3HybridOverlap [mp3Subbands][mp3SamplesPerSubband]float32

func (o *milesMP3HybridOverlap) transform(spectrum *[mp3SpectralSamples]float32, blockType uint8, longSubbands, activeSubbands int) {
	for band := range activeSubbands {
		block := (*[mp3SamplesPerSubband]float32)(spectrum[band*mp3SamplesPerSubband:])
		oddBand := band&1 != 0
		switch {
		case band < longSubbands:
			milesMP3InverseLong_22006220(block, &o[band], &milesMP3HybridWindows[0], oddBand)
		case blockType == mp3ShortBlock:
			milesMP3InverseShort_22006A59(block, &o[band], oddBand)
		default:
			milesMP3InverseLong_22006220(block, &o[band], &milesMP3HybridWindows[blockType], oddBand)
		}
	}
	// ASI 22005FC9 drains the saved overlap without frequency inversion.
	for band := activeSubbands; band < mp3Subbands; band++ {
		block := (*[mp3SamplesPerSubband]float32)(spectrum[band*mp3SamplesPerSubband:])
		*block = o[band]
		clear(o[band][:])
	}
}

type milesMP3DialogState struct {
	overlap   [2]milesMP3HybridOverlap
	synthesis milesMP3SynthesisState
	intensity [2]milesMP3IntensityPositions
	seeking   bool
}

var milesMP3AliasRotations = func() [8]struct{ sin, cos float64 } {
	slopes := [8]float64{-0.6, -0.535, -0.33, -0.185, -0.095, -0.041, -0.0142, -0.0037}
	var rotations [8]struct{ sin, cos float64 }
	for i, slope := range slopes {
		norm := math.Sqrt(1 + float64(slope*slope))
		rotations[i].sin = float64(float32(slope / norm))
		rotations[i].cos = float64(float32(1 / norm))
	}
	return rotations
}()

func milesMP3Antialias_22005110(spectrum *[mp3SpectralSamples]float32, blockType uint8) {
	// Miles skips all boundaries for short blocks, including mixed blocks.
	if blockType == mp3ShortBlock {
		return
	}
	for band := 1; band < mp3Subbands; band++ {
		position := band * mp3SamplesPerSubband
		for i, rotation := range milesMP3AliasRotations {
			lower, upper := position-1-i, position+i
			a, b := float64(spectrum[lower]), float64(spectrum[upper])
			// The x87 subtract and add follow two products at register precision.
			spectrum[lower] = float32(float64(a*rotation.cos) - float64(b*rotation.sin))
			spectrum[upper] = float32(float64(a*rotation.sin) + float64(b*rotation.cos))
		}
	}
}

// ASI 22002196 stores the angle step in single precision before taking the sine.
var milesMP3HybridWindows = func() [4][36]float32 {
	var windows [4][36]float32
	const longStep = float64(float32(math.Pi / 36))
	const shortStep = float64(float32(math.Pi / 12))
	for i := range windows[0] {
		windows[0][i] = float32(math.Sin((float64(i) + 0.5) * longStep))
	}
	copy(windows[1][:18], windows[0][:18])
	copy(windows[3][18:], windows[0][18:])
	for i := range 6 {
		windows[1][18+i] = 1
		windows[1][24+i] = float32(math.Sin((float64(i) + 6.5) * shortStep))
		windows[3][6+i] = float32(math.Sin((float64(i) + 0.5) * shortStep))
		windows[3][12+i] = 1
	}
	return windows
}()

var milesMP3DCT9Cosine = func() [9]float64 {
	var table [9]float64
	for i := range table {
		table[i] = float64(float32(2 * math.Cos(float64(i)*math.Pi/18)))
	}
	return table
}()

type milesMP3LongRotation struct {
	odd, forward, reverse float64
}

var milesMP3LongRotations = func() [9]milesMP3LongRotation {
	var rotations [9]milesMP3LongRotation
	for i := range rotations {
		angle := (float64(i) + 0.5) * math.Pi / 36
		scale := 0.25
		if i == len(rotations)/2 {
			scale = 0.5
		}
		rotations[i] = milesMP3LongRotation{
			odd:     float64(float32(0.5 / math.Cos(2*angle))),
			forward: float64(float32(-scale / math.Cos(angle))),
			reverse: float64(float32(-scale / math.Sin(angle))),
		}
	}
	return rotations
}()

// The long IMDCT splits the neighboring sums into even and odd 9-point
// transforms. Their stores, and the final rotations, round to float32.
func milesMP3InverseLong_22006220(block, overlap *[18]float32, window *[36]float32, oddBand bool) {
	var pairs [2][9]float32
	for i := len(block) - 1; i > 0; i-- {
		block[i] += block[i-1]
	}
	for i := len(block) - 1; i > 1; i -= 2 {
		block[i] += block[i-2]
	}
	for i := range pairs[0] {
		pairs[0][i], pairs[1][i] = block[2*i], block[2*i+1]
	}
	evenMain, evenSide := milesMP3DCT9_2200633C(&pairs[0])
	oddMain, oddSide := milesMP3DCT9_2200633C(&pairs[1])
	var rotated [18]float32
	for i, rotation := range milesMP3LongRotations {
		k := i
		if i > 4 {
			k = 8 - i
		}
		even, odd := float64(evenMain[k]), float64(oddMain[k])
		switch {
		case i < 4:
			even += float64(evenSide[k])
			odd += float64(oddSide[k])
		case i > 4:
			even -= float64(evenSide[k])
			odd -= float64(oddSide[k])
		}
		odd = float64(odd * rotation.odd)
		if i == 4 {
			odd = float64(float32(odd))
		}
		rotated[i] = float32((even + odd) * rotation.forward)
		rotated[17-i] = float32((even - odd) * rotation.reverse)
	}
	for i := range 9 {
		head := float64(-rotated[9+i]) * float64(window[i])
		tail := float64(rotated[9+i]) * float64(window[17-i])
		block[i] = milesMP3AddOverlap(float64(head), overlap[i], oddBand && i&1 != 0)
		block[17-i] = milesMP3AddOverlap(float64(tail), overlap[17-i], oddBand && i&1 == 0)
		overlap[i] = rotated[8-i] * window[18+i]
		overlap[17-i] = rotated[8-i] * window[35-i]
	}
}

// The center term is used once. The other four pairs enter the final
// rotation as sums in the lower half and differences in the upper half.
func milesMP3DCT9_2200633C(x *[9]float32) (main [5]float32, side [4]float32) {
	a, b, c, d, e := float64(x[0]), float64(x[2]), float64(x[4]), float64(x[6]), float64(x[8])
	k := &milesMP3DCT9Cosine
	twice := a + a
	base := float64(float32(twice + d))
	main[0] = float32(base + float64(c*k[4]) + float64(b*k[2]) + float64(e*k[8]))
	main[1] = float32(twice + b - c - d - d - e)
	main[2] = float32(base - float64(c*k[2]) - float64(b*k[8]) + float64(e*k[4]))
	main[3] = float32(base + float64(c*k[8]) - float64(b*k[4]) - float64(e*k[2]))
	main[4] = float32(a - b + c - d + e)

	f, g, h, j := float64(x[1]), float64(x[3]), float64(x[5]), float64(x[7])
	base = float64(float32(g * k[3]))
	side[0] = float32(base + float64(h*k[5]) + float64(f*k[1]) + float64(j*k[7]))
	side[1] = float32((f - h - j) * k[3])
	side[2] = float32(-base - float64(h*k[7]) + float64(f*k[5]) + float64(j*k[1]))
	side[3] = float32(-base + float64(h*k[1]) + float64(f*k[7]) - float64(j*k[5]))
	return main, side
}

func milesMP3AddOverlap(current float64, previous float32, invert bool) float32 {
	if invert {
		return float32(-current - float64(previous))
	}
	return float32(current + float64(previous))
}

var milesMP3ShortRotations = func() [6]float64 {
	var table [6]float64
	for i := range table {
		table[i] = float64(float32(0.5 / math.Cos((float64(i)+0.5)*math.Pi/12)))
	}
	return table
}()

var milesMP3ShortOddRotations = [3]float64{
	milesMP3LongRotations[1].odd,
	milesMP3LongRotations[4].odd,
	milesMP3LongRotations[7].odd,
}

var milesMP3ShortWindow = func() [12]float32 {
	var window [12]float32
	for i := range window {
		w := float32(math.Sin((float64(i) + 0.5) * math.Pi / 12))
		if i >= 3 {
			w = -w
		}
		window[i] = w
	}
	return window
}()

func milesMP3InverseShort_22006A59(block, overlap *[18]float32, oddBand bool) {
	var sum [36]float32
	for window := range 3 {
		// The shared coefficient reader interleaves the three short windows.
		var lane [6]float32
		for i := range lane {
			lane[i] = block[3*i+window]
		}
		for i := len(lane) - 1; i > 0; i-- {
			lane[i] += lane[i-1]
		}
		lane[5] += lane[3]
		lane[3] += lane[1]

		even := milesMP3DCT3(lane[0], lane[2], lane[4])
		odd := milesMP3DCT3(lane[1], lane[3], lane[5])
		var rotated [6]float32
		for i := range even {
			oddTerm := float32(float64(odd[i]) * milesMP3ShortOddRotations[i])
			rotated[i] = float32(float64(even[i]+oddTerm) * milesMP3ShortRotations[i])
			rotated[5-i] = float32(float64(even[i]-oddTerm) * milesMP3ShortRotations[5-i])
		}
		// Each 12-sample window starts six samples after the previous one.
		dst := sum[6+window*6:]
		for i := range 3 {
			dst[i] += float32(rotated[3+i] * milesMP3ShortWindow[i])
			dst[5-i] += float32(rotated[3+i] * milesMP3ShortWindow[5-i])
			dst[6+i] += float32(rotated[2-i] * milesMP3ShortWindow[6+i])
			dst[11-i] += float32(rotated[2-i] * milesMP3ShortWindow[11-i])
		}
	}
	for i := range block {
		block[i] = milesMP3AddOverlap(float64(sum[i]), overlap[i], oddBand && i&1 != 0)
		overlap[i] = sum[18+i]
	}
}

func milesMP3DCT3(x0, x1, x2 float32) [3]float32 {
	weighted := float64(float64(x1) * (milesMP3DCT9Cosine[3] * 0.5))
	base := float64(x0) + float64(x2)*0.5
	return [3]float32{
		float32(base + weighted),
		x0 - x2,
		float32(base - weighted),
	}
}
