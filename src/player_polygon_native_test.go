package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestPlayerPolygonPositionUnchanged421C70(t *testing.T) {
	nan := float32(math.NaN())
	tests := []struct {
		current, previous types.Pointf
		want              bool
	}{
		{types.Ptf(120, 108), types.Ptf(120, 108), true},
		{types.Ptf(121, 108), types.Ptf(120, 108), false},
		{types.Ptf(120, 107), types.Ptf(120, 108), false},
		{types.Ptf(nan, 108), types.Ptf(120, 108), true},
		{types.Ptf(120, nan), types.Ptf(120, 108), true},
		{types.Ptf(nan, 107), types.Ptf(120, 108), false},
		{types.Ptf(121, nan), types.Ptf(120, 108), false},
	}
	for _, tc := range tests {
		if got := playerPolygonPositionUnchanged421C70(tc.current, tc.previous); got != tc.want {
			t.Errorf("unchanged(%v, %v) = %t, want %t", tc.current, tc.previous, got, tc.want)
		}
	}
}
