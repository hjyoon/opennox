package legacy

import "math"

// Explicit conversions separate the original x87 operations and inhibit
// contraction. Match gameplay precision53/chop without changing thread state.
//
//go:noinline
func addFloat64TowardZero(a, b float64) float64 {
	sum := float64(a + b)
	vb := float64(sum - a)
	err := float64(float64(a-float64(sum-vb)) + float64(b-vb))
	if sum > 0 && err < 0 || sum < 0 && err > 0 {
		return math.Nextafter(sum, 0)
	}
	return sum
}

func mulFloat64TowardZero(a, b float64) float64 {
	product := float64(a * b)
	residual := math.FMA(a, b, -product)
	if product > 0 && residual < 0 || product < 0 && residual > 0 {
		return math.Nextafter(product, 0)
	}
	return product
}

func storeFloat32TowardZero(value float64) float32 {
	narrow := float32(value)
	if math.Abs(float64(narrow)) > math.Abs(value) {
		narrow = math.Nextafter32(narrow, 0)
	}
	return narrow
}

// addX87Float32MemoryAndStore performs FLD m32fp, FADD m32fp, and FSTP m32fp.
func addX87Float32MemoryAndStore(loaded, memory float32) float32 {
	const (
		signBit  = 0x80000000
		infinity = 0x7f800000
		quietBit = 0x00400000
	)
	loadedBits, memoryBits := math.Float32bits(loaded), math.Float32bits(memory)
	loadedMagnitude, memoryMagnitude := loadedBits&^signBit, memoryBits&^signBit
	if loadedMagnitude > infinity {
		// FLD quiets a signaling NaN before FADD sees the memory operand.
		// Two quiet NaNs use the larger significand and prefer a positive sign on a tie.
		loadedBits |= quietBit
		loadedMagnitude |= quietBit
		if memoryMagnitude < infinity|quietBit || loadedMagnitude > memoryMagnitude ||
			loadedMagnitude == memoryMagnitude && loadedBits < memoryBits {
			return math.Float32frombits(loadedBits)
		}
	}
	if memoryMagnitude > infinity {
		return math.Float32frombits(memoryBits | quietBit)
	}
	if loadedMagnitude == infinity && loadedBits^memoryBits == signBit {
		return math.Float32frombits(signBit | infinity | quietBit)
	}
	return storeFloat32TowardZero(addFloat64TowardZero(float64(loaded), float64(memory)))
}

// Invalid FISTP produces INT64_MIN. The upper bound is exclusive because
// float64(MaxInt64) rounds up to 2^63.
func x87TruncQword(value float64) int64 {
	if !(value >= -0x1p63 && value < 0x1p63) {
		return math.MinInt64
	}
	return int64(value)
}

func x87TruncQwordLow(value float64) int32 {
	return int32(x87TruncQword(value))
}
