package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

// scaledItemAmountFloat32 applies the game's x87 rounding to FILD, FMUL,
// and the binary32 stack store before the signed integer conversion.
func scaledItemAmountFloat32(value int32, multiplier float32) float32 {
	product := legacycrt.Mul53TowardZero(float64(value), float64(multiplier))
	return legacycrt.Float32TowardZero(product)
}
