package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestObjectUpdateCollider4E7350NativeAdapterUsesNewPosition(t *testing.T) {
	center := &Object{
		WorldPosition: types.Ptf(100, 200),
		NextPosition:  types.Ptf(math.Float32frombits(0x7fa54321), math.Float32frombits(0x80000000)),
	}
	center.Shape.Kind = ShapeKindCenter
	if got := center.UpdateColliderAtNextPosition_4E7350(); got != center {
		t.Fatalf("return = %p, want %p", got, center)
	}
	if got, want := [4]uint32{
		math.Float32bits(center.CollisionBoundsMin.X), math.Float32bits(center.CollisionBoundsMin.Y),
		math.Float32bits(center.CollisionBoundsMax.X), math.Float32bits(center.CollisionBoundsMax.Y),
	}, [4]uint32{0x7fa54321, 0x80000000, 0x7fa54321, 0x80000000}; got != want {
		t.Fatalf("center bounds = %#v, want %#v", got, want)
	}

	circle := &Object{WorldPosition: types.Ptf(100, 200), NextPosition: types.Ptf(12.5, -3.25)}
	circle.Shape.Kind = ShapeKindCircle
	circle.Shape.Circle.Radius = 2.5
	circle.UpdateColliderAtNextPosition_4E7350()
	if got, want := [4]float32{
		circle.CollisionBoundsMin.X, circle.CollisionBoundsMin.Y,
		circle.CollisionBoundsMax.X, circle.CollisionBoundsMax.Y,
	}, [4]float32{10, -5.75, 15, -0.75}; got != want {
		t.Fatalf("circle bounds = %v, want %v", got, want)
	}

	box := &Object{WorldPosition: types.Ptf(100, 200), NextPosition: types.Ptf(10, 20)}
	box.Shape.Kind = ShapeKindBox
	box.Shape.Box.WestX = -4
	box.Shape.Box.NorthY = -7
	box.Shape.Box.EastX = 6
	box.Shape.Box.SouthY = 9
	box.UpdateColliderAtNextPosition_4E7350()
	if got, want := [4]float32{
		box.CollisionBoundsMin.X, box.CollisionBoundsMin.Y,
		box.CollisionBoundsMax.X, box.CollisionBoundsMax.Y,
	}, [4]float32{6, 13, 16, 29}; got != want {
		t.Fatalf("box bounds = %v, want %v", got, want)
	}
}

func TestObjectUpdateCollider4E7350NativeNilFaults(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil object did not panic")
		}
	}()
	var obj *Object
	obj.UpdateColliderAtNextPosition_4E7350()
}
