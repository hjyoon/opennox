package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestElevatorCollision551AE0PlacesPlayerOnPlatform(t *testing.T) {
	update := &ElevatorUpdateData{PlatformHeight: 24}
	elevator := &Object{
		NextPosition: types.Ptf(100, 100),
		UpdateData:   unsafe.Pointer(update),
	}
	elevator.Shape = mapPointInBoxTestShape57B850(40, 40)
	player := &Object{
		ObjClass:      object.ClassPlayer,
		ObjFlags:      object.FlagInHole,
		NextPosition:  types.Ptf(100, 100),
		Elevation:     24,
		VerticalSpeed: 9,
	}
	player.Shape.Kind = ShapeKindCircle
	player.Shape.Circle.Radius = 5

	elevatorCollision551AE0(elevator, player, true, elevatorCollisionHooks551AE0{
		typeIndex: func(string) int { return -1 },
		circleBox: func(*Object, *Object, bool) { t.Fatal("unexpected side collision") },
		boxBox:    func(*Object, *Object) { t.Fatal("unexpected side collision") },
		raise:     (*Object).Raise,
	})

	if !player.ObjFlags.Has(object.FlagOnObject) || player.ObjFlags.Has(object.FlagInHole) {
		t.Fatalf("player support flags = %#x, want ON_OBJECT without IN_HOLE", player.ObjFlags)
	}
	if player.Elevation != 28 || player.VerticalSpeed != 0 {
		t.Fatalf("player height/vertical velocity = %g/%g, want 28/0", player.Elevation, player.VerticalSpeed)
	}
	if player.PendingSyncMask != math.MaxUint32 {
		t.Fatalf("player sync mask = %#x, want MaxUint32", player.PendingSyncMask)
	}
}

func TestElevatorCarryUp53B750MovesPlayerToShaft(t *testing.T) {
	update := &ElevatorUpdateData{PlatformHeight: 40}
	elevator := &Object{
		WorldPosition: types.Ptf(20, 30),
		UpdateData:    unsafe.Pointer(update),
	}
	elevator.Shape = mapPointInBoxTestShape57B850(40, 40)
	shaft := &Object{WorldPosition: types.Ptf(120, 130)}
	shaft.Shape = mapPointInBoxTestShape57B850(40, 40)
	player := &Object{
		ObjClass:      object.ClassPlayer,
		WorldPosition: elevator.WorldPosition,
		Elevation:     40,
	}
	player.Shape.Kind = ShapeKindCircle
	player.Shape.Circle.Radius = 5

	elevatorCarryUp53B750(elevator, elevatorUpdateHooks53B5D0{
		link: func(got *Object, _ unsafe.Pointer) *Object {
			if got != elevator {
				t.Fatalf("link source = %p, want elevator %p", got, elevator)
			}
			return shaft
		},
		eachInCircle: func(center types.Pointf, radius float32, fn func(*Object) bool) {
			if center != elevator.WorldPosition || radius != 64 {
				t.Fatalf("carry search = %v/%g, want %v/64", center, radius, elevator.WorldPosition)
			}
			fn(player)
		},
		pointInBox: func(*types.Pointf, *Shape, *types.Pointf) bool { return true },
		move:       func(unit *Object, pos types.Pointf) { unit.WorldPosition = pos },
		raise:      func(unit *Object, z float32) { unit.Raise(z) },
	})

	if player.WorldPosition != shaft.WorldPosition || player.Elevation != -24 {
		t.Fatalf("carried player position/height = %v/%g, want %v/-24", player.WorldPosition, player.Elevation, shaft.WorldPosition)
	}
}
