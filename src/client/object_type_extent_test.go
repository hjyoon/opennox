package client

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestDrawableCircleExtentStoresOriginalSquare(t *testing.T) {
	var drawable Drawable
	drawable.LinkType(1, &ObjectType{ShapeKind: uint16(server.ShapeKindCircle), ShapeRadius: 3.14})
	// GAME.EXE 0044D1BB stores the square toward zero.
	if got := math.Float32bits(drawable.Shape.Circle.RadiusSquared); got != 0x411dc0ec {
		t.Fatalf("drawable radius square = %#08x, want 0x411dc0ec", got)
	}
}
