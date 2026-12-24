package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestIntersectLinesStoresOriginalSightCoordinates(t *testing.T) {
	ray := types.Rectf{Max: types.Pointf{X: 3, Y: 2}}
	edge := types.Rectf{Min: types.Pointf{X: 1}, Max: types.Pointf{X: 1, Y: 2}}
	point, intersects := IntersectLines(ray, edge)
	// GAME.EXE 00497180 stores 2/3 toward zero with the startup x87 mode.
	if !intersects || point.X != 1 || math.Float32bits(point.Y) != 0x3f2aaaaa {
		t.Fatalf("intersection = %v, %v (Y bits %08x), want (1, 2/3 truncated), true", point, intersects, math.Float32bits(point.Y))
	}
}

func TestIntersectLinesStoresOriginalIndefiniteCoordinates(t *testing.T) {
	tiny := float32(math.SmallestNonzeroFloat32)
	for _, tc := range []struct {
		name          string
		first, second types.Rectf
	}{
		{
			name:   "stored determinant and numerator underflow",
			first:  types.Rectf{Max: types.Pointf{X: tiny, Y: tiny}},
			second: types.Rectf{Min: types.Pointf{X: tiny}, Max: types.Pointf{Y: tiny}},
		},
		{
			name:   "coordinate from infinite slope",
			first:  types.Rectf{Min: types.Pointf{X: -12, Y: float32(math.Inf(1))}, Max: types.Pointf{X: 12, Y: 10}},
			second: types.Rectf{Min: types.Pointf{X: -10, Y: 10}, Max: types.Pointf{X: 10, Y: -10}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			point, ok := IntersectLines(tc.first, tc.second)
			bits := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
			if !ok || bits != [2]uint32{0xffc00000, 0xffc00000} {
				t.Fatalf("intersection produced %08x, %v; GAME.EXE returned two x87 indefinite words", bits, ok)
			}
		})
	}
}
