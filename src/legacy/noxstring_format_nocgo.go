//go:build !cgo

package legacy

import (
	"fmt"
	"math"
	"strconv"
)

func formatFixedNumber(bits uint64, precision int32) (number [32]byte) {
	value := math.Float64frombits(bits)
	var text string
	switch {
	case math.IsNaN(value):
		text = "nan"
		if math.Signbit(value) {
			text = "-nan"
		}
	case math.IsInf(value, 1):
		text = "inf"
	case math.IsInf(value, -1):
		text = "-inf"
	default:
		// Binary64 fractions terminate within 1074 decimal places. Further
		// digits are zeros and cannot change the first 31 output bytes.
		text = strconv.FormatFloat(value, 'f', int(min(precision, 1074)), 64)
	}
	copy(number[:len(number)-1], text)
	return number
}

func formatInvalid(code uint16) {
	panic(fmt.Sprintf("Unhandled format character: '%c'", byte(code)))
}
