package server

import (
	"image"
	"testing"

	"github.com/opennox/libs/types"
)

func TestMapTraceRay535250LeavesNegativeMapEdge(t *testing.T) {
	var s Server
	s.Walls.byPos = make([]*Wall, wallsPerBucket*WallGridSize)
	start := types.Ptf(23, 23)
	end := types.Ptf(-27, 75)
	wantPoint := types.Ptf(-98.25, 76.5)
	wantCell := image.Pt(-123, -456)
	point, cell := wantPoint, wantCell
	if !s.MapTraceRayAt(start, end, &point, &cell, 0) {
		t.Fatal("ray through an empty map was blocked")
	}
	if point != wantPoint || cell != wantCell {
		t.Fatalf("clear ray wrote hit outputs %v, %v", point, cell)
	}
}
