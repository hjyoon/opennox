//go:build !cgo

package legacy

import (
	"fmt"
	"math"
	"strconv"
)

// formatFixedNumber follows GAME.EXE 00568B45, PE32 file offset 0x168B45.
// The PE32 formatter uses seventeen significant decimal digits before
// rounding and padding to the requested fixed precision.
func formatFixedNumber(bits uint64, precision int32) (number [32]byte) {
	value := math.Float64frombits(bits)
	const significantDigits = 17
	var buffer [significantDigits + 1]byte
	buffer[0] = '0'
	digits := buffer[1:]
	point := 1
	switch {
	case math.IsInf(value, 0):
		digits = digits[:copy(digits, "1#INF")]
	case bits == 0xfff8000000000000:
		digits = digits[:copy(digits, "1#IND")]
	case math.IsNaN(value) && bits&(1<<51) == 0:
		digits = digits[:copy(digits, "1#SNAN")]
	case math.IsNaN(value):
		digits = digits[:copy(digits, "1#QNAN")]
	default:
		var scientific [32]byte
		encoded := strconv.AppendFloat(scientific[:0], math.Abs(value), 'e', significantDigits-1, 64)
		digits[0] = encoded[0]
		copy(digits[1:], encoded[2:significantDigits+1])
		exponent, _ := strconv.Atoi(string(encoded[significantDigits+2:]))
		point += exponent
	}

	keep := int64(point) + int64(precision)
	switch {
	case keep < 0:
		digits = nil
	case keep < int64(len(digits)):
		rounded := buffer[:keep+1]
		if digits[keep] >= '5' {
			index := len(rounded) - 1
			for rounded[index] == '9' {
				rounded[index] = '0'
				index--
			}
			rounded[index]++
		}
		digits = rounded[1:]
		if rounded[0] != '0' {
			digits = rounded
			point++
		}
	}

	const limit = len(number) - 1
	out := number[:0]
	if math.Signbit(value) && value != 0 {
		out = append(out, '-')
	}
	if point <= 0 {
		out = append(out, '0')
	} else {
		for i := 0; i < point && len(out) < limit; i++ {
			out = append(out, digitOrZero(digits, i))
		}
	}
	if precision > 0 && len(out) < limit {
		out = append(out, '.')
		for i := int32(0); i < precision && len(out) < limit; i++ {
			out = append(out, digitOrZero(digits, point+int(i)))
		}
	}
	return number
}

func digitOrZero(digits []byte, index int) byte {
	if index < 0 || index >= len(digits) {
		return '0'
	}
	return digits[index]
}

func formatInvalid(code uint16) {
	panic(fmt.Sprintf("Unhandled format character: '%c'", byte(code)))
}
