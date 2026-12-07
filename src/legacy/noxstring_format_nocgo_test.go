//go:build !cgo

package legacy

import (
	"bytes"
	"math"
	"testing"
)

func TestFixedNumberUsesOriginalDecimalRounding(t *testing.T) {
	for _, tc := range []struct {
		value     float64
		precision int32
		want      string
	}{
		{17.625, 2, "17.63"},
		{-17.625, 2, "-17.63"},
		{math.Nextafter(17.625, 0), 2, "17.62"},
		{0.105, 2, "0.11"},
		{math.Copysign(0, -1), 2, "0.00"},
		{math.Nextafter(0, -1), 2, "-0.00"},
		{0.075, 20, "0.07499999999999999700"},
		{math.Inf(1), 2, "1.#J"},
		{math.Float64frombits(0xfff8000000000000), 6, "-1.#IND00"},
		{math.Float64frombits(0x7ff0000000000001), 6, "1.#SNAN0"},
		{1e25, 20, "10000000000000001000000000.0000"},
	} {
		result := formatFixedNumber(math.Float64bits(tc.value), tc.precision)
		got := string(result[:bytes.IndexByte(result[:], 0)])
		if got != tc.want {
			t.Errorf("fixed format for %016x at precision %d = %q, want %q",
				math.Float64bits(tc.value), tc.precision, got, tc.want)
		}
	}
}
