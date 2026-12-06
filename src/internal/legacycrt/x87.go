package legacycrt

import "math"

// Add53TowardZero adds two values with the original startup x87 rounding
// mode for finite intermediates in the binary64 range.
//
//go:noinline
func Add53TowardZero(a, b float64) float64 {
	sum := a + b
	tail := sum - a
	residual := (a - (sum - tail)) + (b - tail)
	if sum > 0 && residual < 0 || sum < 0 && residual > 0 {
		return math.Nextafter(sum, 0)
	}
	return sum
}

// Mul53TowardZero multiplies two values with the same rounding mode.
//
//go:noinline
func Mul53TowardZero(a, b float64) float64 {
	product := a * b
	residual := math.FMA(a, b, -product)
	if product > 0 && residual < 0 || product < 0 && residual > 0 {
		return math.Nextafter(product, 0)
	}
	return product
}

// Div53TowardZero divides two values with the same rounding mode.
//
//go:noinline
func Div53TowardZero(numerator, denominator float64) float64 {
	quotient := numerator / denominator
	residual := math.FMA(-quotient, denominator, numerator)
	if numerator > 0 && residual < 0 || numerator < 0 && residual > 0 {
		return math.Nextafter(quotient, 0)
	}
	return quotient
}

// Float32TowardZero stores a binary64 value as binary32 in that rounding mode.
//
//go:noinline
func Float32TowardZero(value float64) float32 {
	rounded := float32(value)
	if math.Abs(float64(rounded)) > math.Abs(value) {
		return math.Nextafter32(rounded, 0)
	}
	return rounded
}
