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
