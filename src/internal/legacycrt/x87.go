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

// Sqrt53TowardZero takes a square root in the original startup rounding mode.
// The residual detects upward rounding when it is representable in binary64.
//
//go:noinline
func Sqrt53TowardZero(value float64) float64 {
	root := math.Sqrt(value)
	if math.FMA(root, root, -value) > 0 {
		return math.Nextafter(root, 0)
	}
	return root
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

// TruncateSignedDWORD applies the startup FISTP conversion to a signed DWORD.
// A nonfinite or out-of-range operand produces integer-indefinite.
func TruncateSignedDWORD(value float32) int32 {
	if !(value >= -0x1p31 && value < 0x1p31) {
		return math.MinInt32
	}
	return int32(value)
}

// TruncateSignedQWORDLow returns the low DWORD of a signed QWORD FISTP result.
// Integer-indefinite has a zero low DWORD.
func TruncateSignedQWORDLow(value float64) int32 {
	if math.IsNaN(value) || value >= 0x1p63 || value < -0x1p63 {
		return 0
	}
	return int32(int64(math.Trunc(value)))
}
