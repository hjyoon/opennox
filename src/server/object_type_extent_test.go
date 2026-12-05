package server

import (
	"log/slog"
	"math"
	"testing"

	"github.com/opennox/libs/things"
)

func TestObjectTypeCircleExtentStoresOriginalSquare(t *testing.T) {
	var objectTypes serverObjTypes
	objectTypes.init(slog.Default())
	objectTypes.Free()
	t.Cleanup(objectTypes.Free)
	const id = "CircleExtent"
	err := objectTypes.ReadObjectType(&things.Thing{Name: id, Extent: things.Circle{R: 3.14}})
	if err != nil {
		t.Fatal(err)
	}
	shape := objectTypes.ByID(id).Shape
	// GAME.EXE 00423B5F stores 0x411dc0ec for radius word 0x4048f5c3.
	if got := math.Float32bits(shape.Circle.RadiusSquared); shape.Kind != ShapeKindCircle || got != 0x411dc0ec {
		t.Fatalf("shape kind = %d, radius square = %#08x", shape.Kind, got)
	}
}
