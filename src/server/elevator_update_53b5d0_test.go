package server

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func elevatorTestObject53B5D0(t *testing.T, shaft bool) *Object {
	t.Helper()
	unit := monsterActionTestObject50A910(t)
	if shaft {
		update := new(ElevatorShaftUpdateData)
		unit.UpdateData = unsafe.Pointer(update)
		unit.ObjClass = object.ClassElevatorShaft
	} else {
		update := new(ElevatorUpdateData)
		unit.UpdateData = unsafe.Pointer(update)
		unit.ObjClass = object.ClassElevator
	}
	return unit
}

func elevatorTestHooks53B5D0(frame, tickRate uint32, links map[*Object]*Object, events *[]string) elevatorUpdateHooks53B5D0 {
	return elevatorUpdateHooks53B5D0{
		frame:    func() uint32 { return frame },
		tickRate: func() uint32 { return tickRate },
		link:     func(unit *Object, _ unsafe.Pointer) *Object { return links[unit] },
		needSync: func(unit *Object) { *events = append(*events, fmt.Sprintf("sync:%p", unit)) },
		audio: func(unit *Object, upward bool) {
			*events = append(*events, fmt.Sprintf("audio:%p:%t", unit, upward))
		},
		eachInCircle: func(types.Pointf, float32, func(*Object) bool) {},
		pointInBox:   func(*types.Pointf, *Shape, *types.Pointf) bool { return true },
		move: func(unit *Object, pos types.Pointf) {
			*events = append(*events, fmt.Sprintf("move:%p:%v", unit, pos))
		},
		raise: func(unit *Object, z float32) {
			*events = append(*events, fmt.Sprintf("raise:%p:%g", unit, z))
		},
		queueCollision: func(unit *Object) {
			*events = append(*events, fmt.Sprintf("collision:%p", unit))
		},
	}
}

func TestElevatorUpdate53B5D0StateCycle(t *testing.T) {
	elevator := elevatorTestObject53B5D0(t, false)
	shaft := elevatorTestObject53B5D0(t, true)
	elevator.ObjFlags = object.FlagEnabled | object.FlagShort
	links := map[*Object]*Object{elevator: shaft, shaft: elevator}
	var events []string

	hooks := elevatorTestHooks53B5D0(31, 30, links, &events)
	elevatorUpdate53B5D0(elevator, hooks)
	update := elevator.UpdateDataElevator()
	if update.MovementState != 3 || fmt.Sprint(events) != fmt.Sprint([]string{fmt.Sprintf("audio:%p:true", elevator)}) {
		t.Fatalf("start-up = state %d events %v", update.MovementState, events)
	}

	events = nil
	hooks = elevatorTestHooks53B5D0(32, 30, links, &events)
	update.PlatformHeight = 18
	elevatorUpdate53B5D0(elevator, hooks)
	if update.PlatformHeight != 20 || elevator.ObjFlags.Has(object.FlagShort) || elevator.ObjFlags.Has(object.FlagNoCollide) {
		t.Fatalf("rising = height %d flags %#x", update.PlatformHeight, elevator.ObjFlags)
	}
	wantSync := []string{fmt.Sprintf("sync:%p", elevator), fmt.Sprintf("sync:%p", shaft)}
	if fmt.Sprint(events) != fmt.Sprint(wantSync) {
		t.Fatalf("rising events = %v, want %v", events, wantSync)
	}

	update.PlatformHeight = 63
	elevatorUpdate53B5D0(elevator, hooks)
	if update.PlatformHeight != 64 || update.MovementState != 2 || elevator.StateFrame != 32 {
		t.Fatalf("upper stop = (%d,%d,%d), want (64,2,32)", update.PlatformHeight, update.MovementState, elevator.StateFrame)
	}

	events = nil
	hooks = elevatorTestHooks53B5D0(63, 30, links, &events)
	elevatorUpdate53B5D0(elevator, hooks)
	if update.MovementState != 1 || fmt.Sprint(events) != fmt.Sprint([]string{fmt.Sprintf("audio:%p:false", elevator)}) {
		t.Fatalf("start-down = state %d events %v", update.MovementState, events)
	}

	update.PlatformHeight = 2
	events = nil
	elevatorUpdate53B5D0(elevator, hooks)
	if update.PlatformHeight != 0 || !elevator.ObjFlags.Has(object.FlagShort) || elevator.ObjFlags.Has(object.FlagNoCollide) {
		t.Fatalf("lowering = height %d flags %#x", update.PlatformHeight, elevator.ObjFlags)
	}
	elevatorUpdate53B5D0(elevator, hooks)
	if update.MovementState != 0 || elevator.StateFrame != 63 {
		t.Fatalf("lower stop = (%d,%d), want (0,63)", update.MovementState, elevator.StateFrame)
	}
}

func TestElevatorShaftUpdate53B380TracksElevator(t *testing.T) {
	elevator := elevatorTestObject53B5D0(t, false)
	shaft := elevatorTestObject53B5D0(t, true)
	elevator.UpdateDataElevator().MovementState = 3
	links := map[*Object]*Object{shaft: elevator}
	var events []string
	hooks := elevatorTestHooks53B5D0(1, 30, links, &events)
	elevatorShaftUpdate53B380(shaft, hooks)
	want := []string{fmt.Sprintf("collision:%p", shaft), fmt.Sprintf("audio:%p:true", shaft)}
	if shaft.UpdateDataElevatorShaft().PreviousElevatorState != 3 || fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("shaft update = state %d events %v, want %v", shaft.UpdateDataElevatorShaft().PreviousElevatorState, events, want)
	}
}

func TestElevatorCarriesPlayerRoundTrip(t *testing.T) {
	elevator := elevatorTestObject53B5D0(t, false)
	shaft := elevatorTestObject53B5D0(t, true)
	elevator.WorldPosition = types.Ptf(20, 30)
	elevator.NextPosition = elevator.WorldPosition
	elevator.Shape = mapPointInBoxTestShape57B850(40, 40)
	shaft.WorldPosition = types.Ptf(120, 130)
	shaft.NextPosition = shaft.WorldPosition
	shaft.Shape = mapPointInBoxTestShape57B850(40, 40)

	update := elevator.UpdateDataElevator()
	update.MovementState = 3
	links := map[*Object]*Object{elevator: shaft, shaft: elevator}
	player := &Object{
		ObjClass:         object.ClassPlayer,
		ObjFlags:         object.FlagOnObject,
		WorldPosition:    elevator.WorldPosition,
		NextPosition:     elevator.WorldPosition,
		PreviousPosition: elevator.WorldPosition,
		Elevation:        4,
	}
	player.Shape.Kind = ShapeKindCircle
	player.Shape.Circle.Radius = 5

	var frame uint32
	hooks := elevatorUpdateHooks53B5D0{
		frame:    func() uint32 { return frame },
		tickRate: func() uint32 { return 30 },
		link:     func(unit *Object, _ unsafe.Pointer) *Object { return links[unit] },
		needSync: func(*Object) {},
		audio:    func(*Object, bool) {},
		eachInCircle: func(_ types.Pointf, _ float32, fn func(*Object) bool) {
			fn(player)
		},
		pointInBox: MapPointInBox57B850,
		move: func(unit *Object, pos types.Pointf) {
			unit.WorldPosition = pos
			unit.NextPosition = pos
			unit.PreviousPosition = pos
		},
		raise:          func(unit *Object, z float32) { unit.Raise(z) },
		queueCollision: func(*Object) {},
	}
	platformCollision := elevatorCollisionHooks551AE0{
		typeIndex: func(string) int { return -1 },
		circleBox: func(*Object, *Object, bool) {},
		boxBox:    func(*Object, *Object) {},
		raise:     (*Object).Raise,
	}
	shaftCollision := elevatorShaftCollisionHooks551C40{
		typeIndex: func(string) int { return -1 },
		link:      func(unit *Object, _ unsafe.Pointer) *Object { return links[unit] },
		raise:     (*Object).Raise,
	}
	step := func() {
		frame++
		elevatorUpdate53B5D0(elevator, hooks)
		elevatorShaftUpdate53B380(shaft, hooks)
		elevatorCollision551AE0(elevator, player, true, platformCollision)
		elevatorShaftCollision551C40(shaft, player, shaftCollision)
	}

	for steps := 0; update.MovementState == 3 && steps < 64; steps++ {
		step()
	}
	if update.PlatformHeight != 64 || update.MovementState != 2 {
		t.Fatalf("upper stop = height/state %d/%d, want 64/2", update.PlatformHeight, update.MovementState)
	}
	if player.WorldPosition != shaft.WorldPosition || player.Elevation != 4 || !player.ObjFlags.Has(object.FlagOnObject) {
		t.Fatalf("upper passenger = pos %v z %g flags %#x, want %v/4/ON_OBJECT",
			player.WorldPosition, player.Elevation, player.ObjFlags, shaft.WorldPosition)
	}

	update.MovementState = 1
	for steps := 0; update.MovementState == 1 && steps < 64; steps++ {
		step()
	}
	if update.PlatformHeight != 0 || update.MovementState != 0 {
		t.Fatalf("lower stop = height/state %d/%d, want 0/0", update.PlatformHeight, update.MovementState)
	}
	if player.WorldPosition != elevator.WorldPosition || player.Elevation != 4 || !player.ObjFlags.Has(object.FlagOnObject) {
		t.Fatalf("lower passenger = pos %v z %g flags %#x, want %v/4/ON_OBJECT",
			player.WorldPosition, player.Elevation, player.ObjFlags, elevator.WorldPosition)
	}
}

func TestElevatorSound53B490(t *testing.T) {
	tests := []struct {
		material uint16
		subclass object.SubClass
		up, down uint32
	}{
		{8, 0, 257, 258},
		{16, 0x20, 253, 254},
		{16, 0x40, 259, 260},
		{16, 0, 251, 252},
		{32, 0x2, 255, 256},
		{32, 0, 249, 250},
	}
	for _, tc := range tests {
		unit := &Object{Material: tc.material, ObjSubClass: tc.subclass}
		if up, down := uint32(elevatorSound53B490(unit, true)), uint32(elevatorSound53B490(unit, false)); up != tc.up || down != tc.down {
			t.Errorf("material %d subclass %#x = (%d,%d), want (%d,%d)", tc.material, tc.subclass, up, down, tc.up, tc.down)
		}
	}
}
