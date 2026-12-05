package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestObjectUpdateCollider4E7290NativeAdapter(t *testing.T) {
	center := &Object{WorldPosition: types.Ptf(math.Float32frombits(0x7fa12345), math.Float32frombits(0x80000000))}
	center.Shape.Kind = ShapeKindCenter
	if got := center.UpdateColliderAtCurrentPosition_4E7290(); got != center {
		t.Fatalf("return = %p, want %p", got, center)
	}
	if got, want := [4]uint32{
		math.Float32bits(center.CollisionBoundsMin.X), math.Float32bits(center.CollisionBoundsMin.Y),
		math.Float32bits(center.CollisionBoundsMax.X), math.Float32bits(center.CollisionBoundsMax.Y),
	}, [4]uint32{0x7fa12345, 0x80000000, 0x7fa12345, 0x80000000}; got != want {
		t.Fatalf("center bounds = %#v, want %#v", got, want)
	}

	circle := &Object{WorldPosition: types.Ptf(12.5, -3.25)}
	circle.Shape.Kind = ShapeKindCircle
	circle.Shape.Circle.Radius = 2.5
	circle.UpdateColliderAtCurrentPosition_4E7290()
	if got, want := [4]float32{
		circle.CollisionBoundsMin.X, circle.CollisionBoundsMin.Y,
		circle.CollisionBoundsMax.X, circle.CollisionBoundsMax.Y,
	}, [4]float32{10, -5.75, 15, -0.75}; got != want {
		t.Fatalf("circle bounds = %v, want %v", got, want)
	}

	box := &Object{WorldPosition: types.Ptf(10, 20)}
	box.Shape.Kind = ShapeKindBox
	box.Shape.Box.WestX = -4
	box.Shape.Box.NorthY = -7
	box.Shape.Box.EastX = 6
	box.Shape.Box.SouthY = 9
	box.UpdateColliderAtCurrentPosition_4E7290()
	if got, want := [4]float32{
		box.CollisionBoundsMin.X, box.CollisionBoundsMin.Y,
		box.CollisionBoundsMax.X, box.CollisionBoundsMax.Y,
	}, [4]float32{6, 13, 16, 29}; got != want {
		t.Fatalf("box bounds = %v, want %v", got, want)
	}

	unknown := &Object{CollisionBoundsMin: types.Ptf(1, 2), CollisionBoundsMax: types.Ptf(3, 4)}
	unknown.Shape.Kind = 99
	unknown.UpdateColliderAtCurrentPosition_4E7290()
	if unknown.CollisionBoundsMin != types.Ptf(1, 2) || unknown.CollisionBoundsMax != types.Ptf(3, 4) {
		t.Fatalf("unknown shape changed bounds to %v..%v", unknown.CollisionBoundsMin, unknown.CollisionBoundsMax)
	}
}

func TestObjectUpdateCollider4E7290NativeNilFaults(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil object did not panic")
		}
	}()
	var obj *Object
	obj.UpdateColliderAtCurrentPosition_4E7290()
}

func TestObjectUpdateCollider4E7290NaNOperandOrder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		position uint32
		radius   uint32
		minimum  uint32
		maximum  uint32
	}{
		{"positive radius NaN", 0x41480000, 0x7fc00011, 0x7fc00011, 0x7fc00011},
		{"negative radius NaN", 0x41480000, 0xffc00011, 0xffc00011, 0xffc00011},
		{"signaling operands", 0x7f800001, 0xff800ca5, 0x7fc00001, 0xffc00ca5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			position := math.Float32frombits(tc.position)
			obj := Object{WorldPosition: types.Ptf(position, position)}
			obj.Shape.Kind = ShapeKindCircle
			obj.Shape.Circle.Radius = math.Float32frombits(tc.radius)
			obj.UpdateColliderAtCurrentPosition_4E7290()
			got := [4]uint32{
				math.Float32bits(obj.CollisionBoundsMin.X), math.Float32bits(obj.CollisionBoundsMin.Y),
				math.Float32bits(obj.CollisionBoundsMax.X), math.Float32bits(obj.CollisionBoundsMax.Y),
			}
			if want := [4]uint32{tc.minimum, tc.minimum, tc.maximum, tc.maximum}; got != want {
				t.Fatalf("bounds = %08x, want %08x", got, want)
			}
		})
	}
}
