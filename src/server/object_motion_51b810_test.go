package server

import (
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestIntegrateObjectMotionPreservesX87Operands_51B810(t *testing.T) {
	obj := Object{
		NextPosition:       types.Ptf(105.25, 222.75),
		MovementForce:      types.Ptf(math.Float32frombits(0x7fc01111), math.Float32frombits(0xff804444)),
		HorizontalVelocity: types.Ptf(math.Float32frombits(0x7f803333), math.Float32frombits(0x7fc01111)),
		LinearDrag:         .81,
		Shape:              Shape{Kind: ShapeKindCenter},
	}
	world := obj.NextPosition

	IntegrateObjectMotion51B810(&obj)

	// 0051B815 loads and quiets its operand. 0051B818 uses a memory
	// operand, so the quiet NaN on the stack takes precedence on X.
	// On Y, FLD has already quieted the larger payload from the force.
	want := [2]uint32{0x7fc01111, 0xffc04444}
	for _, point := range []types.Pointf{obj.HorizontalVelocity, obj.NextPosition} {
		if got := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}; got != want {
			t.Fatalf("motion bits = %08x, want %08x", got, want)
		}
	}
	if obj.WorldPosition != world || obj.CollisionBoundsMin != world || obj.CollisionBoundsMax != world {
		t.Fatalf("world position and bounds = %v, %v..%v, want %v", obj.WorldPosition, obj.CollisionBoundsMin, obj.CollisionBoundsMax, world)
	}
}

func TestBouncyFallUsesX87Indefinite_51B974(t *testing.T) {
	obj := Object{
		ObjClass:        object.ClassPlayer,
		ObjFlags:        object.FlagBouncy,
		Elevation:       float32(math.Inf(-1)),
		VerticalSpeed:   float32(math.Inf(1)),
		BounceScaleBits: math.Float32bits(9),
	}
	var raised []uint32
	UpdateObjectFall51B870(&obj, ObjectFallRuntime51B870{
		Raise: func(unit *Object, height float32) {
			raised = append(raised, math.Float32bits(height))
			if height < unit.Elevation || height > unit.Elevation {
				unit.Elevation = height
			}
		},
	})
	// The first raise receives the result of -Inf + Inf at 0051B977.
	if want := []uint32{0xffc00000, 0, 0}; !slices.Equal(raised, want) {
		t.Fatalf("raise arguments = %08x, want %08x", raised, want)
	}
	if obj.Elevation != 0 || obj.VerticalSpeed != 0 {
		t.Fatalf("landing height = %g, vertical speed = %g", obj.Elevation, obj.VerticalSpeed)
	}
}

func TestFallingLandingReadsStateAfterEnqueue_51BA72(t *testing.T) {
	obj := Object{ObjClass: object.ClassMonster, Elevation: 1, VerticalSpeed: -9.75}
	var events []string
	UpdateObjectFall51B870(&obj, ObjectFallRuntime51B870{
		Raise: func(unit *Object, height float32) {
			events = append(events, "raise")
			unit.Elevation = height
		},
		Enqueue: func(unit *Object) {
			events = append(events, "enqueue")
			if unit.Elevation != -8.75 || unit.VerticalSpeed != -10.75 || unit.ObjFlags.Has(object.FlagFalling) {
				t.Fatalf("queued with height %g, vertical speed %g, flags %#x", unit.Elevation, unit.VerticalSpeed, unit.ObjFlags)
			}
			unit.VerticalSpeed = -12
			unit.ObjClass = object.ClassPlayer
		},
		LandingSound: func(unit *Object) {
			events = append(events, "sound")
			if unit.Elevation != -8.75 || unit.VerticalSpeed != -12 {
				t.Fatalf("played sound with height %g and vertical speed %g", unit.Elevation, unit.VerticalSpeed)
			}
		},
	})
	if want := []string{"raise", "enqueue", "sound", "raise"}; !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if obj.Elevation != 0 || obj.VerticalSpeed != 0 {
		t.Fatalf("landing height = %g, vertical speed = %g", obj.Elevation, obj.VerticalSpeed)
	}
}
