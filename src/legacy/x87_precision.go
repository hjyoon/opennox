package legacy

import "math"

const x87IndefiniteFloat64Bits = 0xfff8000000000000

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

// FLD m32fp quiets a signaling NaN as it widens the value.
func loadX87Float32(value float32) float64 {
	bits := math.Float32bits(value)
	if bits&0x7fffffff > 0x7f800000 {
		value = math.Float32frombits(bits | 0x00400000)
	}
	return float64(value)
}

func x87Float32MemoryNaN(loaded float64, memory float32) (float64, bool) {
	const magnitudeMask = 0x7fffffffffffffff
	loadedBits := math.Float64bits(loaded)
	loadedMagnitude := loadedBits & magnitudeMask
	memoryMagnitude := math.Float32bits(memory) & 0x7fffffff
	if loadedMagnitude > 0x7ff0000000000000 {
		if memoryMagnitude < 0x7fc00000 {
			return loaded, true
		}
		// Two quiet NaNs use the larger significand and prefer a positive sign on a tie.
		operand := loadX87Float32(memory)
		operandBits := math.Float64bits(operand)
		operandMagnitude := operandBits & magnitudeMask
		if operandMagnitude > loadedMagnitude || operandMagnitude == loadedMagnitude && operandBits < loadedBits {
			return operand, true
		}
		return loaded, true
	}
	if memoryMagnitude > 0x7f800000 {
		return loadX87Float32(memory), true
	}
	return 0, false
}

// FADD m32fp combines the loaded value with a binary32 memory operand.
func addX87Float32Memory(loaded float64, memory float32) float64 {
	if result, ok := x87Float32MemoryNaN(loaded, memory); ok {
		return result
	}
	operand := float64(memory)
	if math.IsInf(loaded, 0) && loaded == -operand {
		return math.Float64frombits(x87IndefiniteFloat64Bits)
	}
	return addFloat64TowardZero(loaded, operand)
}

func addX87Float32MemoryAndStore(loaded, memory float32) float32 {
	return storeFloat32TowardZero(addX87Float32Memory(loadX87Float32(loaded), memory))
}

func subX87Float32Memory(loaded float64, memory float32) float64 {
	// FSUB preserves the sign and payload of a memory NaN.
	if math.Float32bits(memory)&0x7fffffff <= 0x7f800000 {
		memory = -memory
	}
	return addX87Float32Memory(loaded, memory)
}

func subX87Float32MemoryAndStore(loaded, memory float32) float32 {
	return storeFloat32TowardZero(subX87Float32Memory(loadX87Float32(loaded), memory))
}

// FMUL m32fp propagates NaN operands and produces the x87 indefinite for zero times infinity.
func mulX87Float32Memory(loaded float64, memory float32) float64 {
	if result, ok := x87Float32MemoryNaN(loaded, memory); ok {
		return result
	}
	operand := float64(memory)
	if loaded == 0 && math.IsInf(operand, 0) || operand == 0 && math.IsInf(loaded, 0) {
		return math.Float64frombits(x87IndefiniteFloat64Bits)
	}
	return mulFloat64TowardZero(loaded, operand)
}

// FDIV m32fp widens a binary32 memory operand before division.
func divX87Float32Memory(loaded float64, memory float32) float64 {
	if result, ok := x87Float32MemoryNaN(loaded, memory); ok {
		return result
	}
	operand := float64(memory)
	if loaded == 0 && operand == 0 || math.IsInf(loaded, 0) && math.IsInf(operand, 0) {
		return math.Float64frombits(x87IndefiniteFloat64Bits)
	}
	return divFloat64TowardZero(loaded, operand)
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
