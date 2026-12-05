package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMoverUpdateNativeState0KeepsTransientPointersOutOfPE32Record54F740(t *testing.T) {
	s := newMoverStateServer(t)
	units := int32(-7)
	data := &MoverUpdateData{
		MovementState:                  0,
		SpeedUnitsBits:                 math.Float32frombits(uint32(units)),
		StartWaypointIndex:             0x101,
		DestinationWaypointPointerPE32: 0xfefefefe,
		DestinationWaypointIndex:       0x102,
		PreviousWaypointPointerPE32:    0xedededed,
		PreviousWaypointIndex:          0x103,
		TargetObjectPointerPE32:        0xdcdcdcdc,
		TargetExtent:                   0xabcdef81,
	}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		// PE32 uses these fields as live pointer slots, so poison values are
		// invalid inputs there. The 64-bit sidecar path must ignore them.
		data.DestinationWaypointPointerPE32, data.PreviousWaypointPointerPE32, data.TargetObjectPointerPE32 = 0, 0, 0
	}
	source := &Object{
		ObjFlags:     object.Flags(moverUpdateActiveFlag54F740),
		UpdateData:   unsafe.Pointer(data),
		serverHandle: s.handle,
	}
	target := &Object{
		ObjFlags:      object.Flags(moverUpdateTargetRequiredFlag54F740),
		WorldPosition: types.Pointf{X: 31.5, Y: -47.25},
		serverHandle:  s.handle,
	}
	start := &Waypoint{Index: 0x101}
	preloaded3 := &Waypoint{Index: 0x102}
	preloaded5 := &Waypoint{Index: 0x103}
	waypoints := map[uint32]*Waypoint{
		0x101: start,
		0x102: preloaded3,
		0x103: preloaded5,
	}
	var moves int
	var movedObject *Object
	var movedPosition types.Pointf
	var removed bool

	moverUpdateNative54F740(source, moverUpdateNativeDeps54F740{
		objectByExtent: func(extent uint32) *Object {
			if extent != data.TargetExtent {
				t.Fatalf("target extent = %#x, want %#x", extent, data.TargetExtent)
			}
			return target
		},
		waypointByID: func(id uint32) *Waypoint { return waypoints[id] },
		randomInt: func(_, _ int) int {
			t.Fatal("state 0 must not request random selection")
			return 0
		},
		move: func(obj *Object, position types.Pointf) {
			moves++
			movedObject, movedPosition = obj, position
		},
		removeUpdatable: func(*Object) { removed = true },
	})

	if removed || moves != 1 || movedObject != source || movedPosition != target.WorldPosition {
		t.Fatalf("remove/move = %v/%d/%p/%+v, want false/1/%p/%+v",
			removed, moves, movedObject, movedPosition, source, target.WorldPosition)
	}
	if data.MovementState != 1 || source.BaseMovementSpeed != -1.75 || source.MovementSpeed != -1.75 {
		t.Fatalf("state/speed = %d/%g/%g, want 1/-1.75/-1.75",
			data.MovementState, source.BaseMovementSpeed, source.MovementSpeed)
	}
	if got := source.MoverTargetFor(data); got != target {
		t.Fatalf("native target = %p, want %p", got, target)
	}
	if got := source.MoverWaypointFor(data, 3); got != start {
		t.Fatalf("native waypoint 3 = %p, want %p", got, start)
	}
	if got := source.MoverWaypointFor(data, 5); got != nil {
		t.Fatalf("native waypoint 5 = %p, want nil", got)
	}
	if data.DestinationWaypointPointerPE32 != 0 || data.PreviousWaypointPointerPE32 != 0 || data.TargetObjectPointerPE32 != 0 {
		t.Fatalf("PE32 pointer slots = %#x/%#x/%#x, want zero",
			data.DestinationWaypointPointerPE32, data.PreviousWaypointPointerPE32, data.TargetObjectPointerPE32)
	}
	if data.StartWaypointIndex != 0x101 || data.DestinationWaypointIndex != 0x102 || data.PreviousWaypointIndex != 0x103 || data.TargetExtent != 0xabcdef81 {
		t.Fatalf("fixed IDs changed: %+v", *data)
	}
}

func TestMoverUpdateNativeState1UsesNativeWaypointGraph54F740(t *testing.T) {
	s := newMoverStateServer(t)
	data := &MoverUpdateData{MovementState: 1, TargetExtent: 44}
	source := &Object{
		ObjFlags:           object.Flags(moverUpdateActiveFlag54F740),
		WorldPosition:      types.Pointf{X: 10, Y: 20},
		HorizontalVelocity: types.Pointf{X: 1, Y: 1},
		MovementSpeed:      5,
		UpdateData:         unsafe.Pointer(data),
		serverHandle:       s.handle,
	}
	target := &Object{ObjFlags: object.Flags(moverUpdateTargetRequiredFlag54F740), serverHandle: s.handle}
	previous := &Waypoint{Index: 1}
	next := &Waypoint{Index: 2, WorldPosition: types.Pointf{X: 13, Y: 24}}
	current := &Waypoint{
		Index:         3,
		WorldPosition: types.Pointf{X: 9, Y: 19},
		LinkCount:     2,
	}
	current.Links[0].Waypoint = previous
	current.Links[1].Waypoint = next
	source.SetMoverTargetFor(data, target)
	source.SetMoverWaypointFor(data, 3, current)
	source.SetMoverWaypointFor(data, 5, previous)
	var movedObject *Object
	var movedPosition types.Pointf

	moverUpdateNative54F740(source, moverUpdateNativeDeps54F740{
		objectByExtent: func(uint32) *Object {
			t.Fatal("cached native target must avoid extent lookup")
			return nil
		},
		waypointByID: func(uint32) *Waypoint {
			t.Fatal("zero waypoint IDs must avoid lookup")
			return nil
		},
		randomInt: func(minimum, maximum int) int {
			if minimum != 0 || maximum != 1 {
				t.Fatalf("random bounds = %d..%d, want 0..1", minimum, maximum)
			}
			return 1
		},
		move: func(obj *Object, position types.Pointf) {
			movedObject, movedPosition = obj, position
		},
		removeUpdatable: func(*Object) { t.Fatal("state 1 must stay updatable") },
	})

	if got := source.MoverWaypointFor(data, 3); got != next {
		t.Fatalf("selected native waypoint = %p, want %p", got, next)
	}
	if got := source.MoverWaypointFor(data, 5); got != current {
		t.Fatalf("previous native waypoint = %p, want %p", got, current)
	}
	if movedObject != target || movedPosition != source.WorldPosition {
		t.Fatalf("target move = %p/%+v, want %p/%+v", movedObject, movedPosition, target, source.WorldPosition)
	}
	if source.HorizontalVelocity.X == 0 || source.HorizontalVelocity.Y == 0 {
		t.Fatalf("steering velocity = %+v, want both components", source.HorizontalVelocity)
	}
	if data.DestinationWaypointPointerPE32 != 0 || data.PreviousWaypointPointerPE32 != 0 || data.TargetObjectPointerPE32 != 0 {
		t.Fatalf("PE32 pointer slots = %#x/%#x/%#x, want zero",
			data.DestinationWaypointPointerPE32, data.PreviousWaypointPointerPE32, data.TargetObjectPointerPE32)
	}
}
