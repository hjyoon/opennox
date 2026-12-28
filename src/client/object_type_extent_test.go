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

func TestDrawableLinkTypeUsesLowShapeKindByte(t *testing.T) {
	var drawable Drawable
	drawable.LinkType(1, &ObjectType{
		ShapeKind: 0xA503, ShapeBoxWidth: 24, ShapeBoxHeight: 12,
	})
	// GAME.EXE 0044D1A6 reads a byte, and 0044D1E0 calculates the box corners.
	want := server.ShapeBox{Width: 24, Height: 12}
	want.Calc()
	if drawable.Shape.Kind != server.ShapeKindBox || drawable.Shape.Box != want {
		t.Fatalf("shape = %+v, want kind %d and box %+v", drawable.Shape, server.ShapeKindBox, want)
	}
}
