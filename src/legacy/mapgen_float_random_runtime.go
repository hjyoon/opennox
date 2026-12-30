package legacy

import "math"

const mapgenFloatRandomScale_583080 = 0x1.0002p-15

// GAME.EXE 00526BC0 subtracts the bounds, multiplies by the CRT draw and
// the binary32 scale, then adds the lower bound in precision53/chop.
func mapgenFloatRandomFromDraw(draw uint32, low, high float32) float64 {
	width := subX87Float32Memory(loadX87Float32(high), low)
	scaled := width
	switch {
	case draw == 0 && math.IsInf(width, 0):
		scaled = math.Float64frombits(x87IndefiniteFloat64Bits)
	case !math.IsNaN(width):
		scaled = mulFloat64TowardZero(float64(draw), width)
		scaled = mulFloat64TowardZero(scaled, mapgenFloatRandomScale_583080)
	}
	return addX87Float32Memory(scaled, low)
}

func mapgenRandomFloat_526BC0(low, high float32) float64 {
	return mapgenFloatRandomFromDraw(uint32(legacyCRTNextRand()), low, high)
}
