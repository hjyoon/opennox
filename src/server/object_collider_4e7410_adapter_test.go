package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestObjectColliderAllowed4E7410NativeAdapter(t *testing.T) {
	noCollide := &Object{
		ObjFlags:           object.FlagNoCollide,
		CollisionBoundsMin: types.Ptf(1, 2),
		CollisionBoundsMax: types.Ptf(3, 4),
	}
	noCollide.Shape.Kind = 99
	if got := noCollide.ColliderBoundsAllowed_4E7410(); got != 1 {
		t.Fatalf("NoCollide result = %d, want 1", got)
	}
	if noCollide.CollisionBoundsMin != types.Ptf(1, 2) || noCollide.CollisionBoundsMax != types.Ptf(3, 4) {
		t.Fatalf("NoCollide bounds changed to %v..%v", noCollide.CollisionBoundsMin, noCollide.CollisionBoundsMax)
	}

	current := &Object{WorldPosition: types.Ptf(10, 20), NextPosition: types.Ptf(1000, 2000)}
	current.Shape.Kind = ShapeKindCircle
	current.Shape.Circle.Radius = 42
	if got := current.ColliderBoundsAllowed_4E7410(); got != 1 {
		t.Fatalf("radius-42 result = %d, want 1", got)
	}
	if current.CollisionBoundsMin != types.Ptf(-32, -22) || current.CollisionBoundsMax != types.Ptf(52, 62) {
		t.Fatalf("bounds = %v..%v, want current-position bounds", current.CollisionBoundsMin, current.CollisionBoundsMax)
	}

	current.Shape.Circle.Radius = 42.5
	if got := current.ColliderBoundsAllowed_4E7410(); got != 0 {
		t.Fatalf("radius-42.5 result = %d, want 0", got)
	}

	unordered := &Object{WorldPosition: types.Ptf(math.Float32frombits(0x7fa54321), 0)}
	unordered.Shape.Kind = ShapeKindCenter
	if got := unordered.ColliderBoundsAllowed_4E7410(); got != 1 {
		t.Fatalf("unordered result = %d, want 1", got)
	}
}

func TestObjectColliderAllowed4E7410NativeNilFaults(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil object did not panic")
		}
	}()
	var obj *Object
	obj.ColliderBoundsAllowed_4E7410()
}
