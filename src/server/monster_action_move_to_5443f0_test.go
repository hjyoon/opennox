package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func moveToMonsterTestObject5443F0(t *testing.T) *Object {
	t.Helper()
	unit := passiveMonsterTestObject547210(t)
	unit.WorldPosition = types.Ptf(100, 200)
	unit.BaseMovementSpeed = 2
	update := unit.UpdateDataMonster()
	update.AIStackIndex = 0
	update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_MOVE_TO)}
	update.AIStack[0].SetArgs(types.Ptf(300, 400), uint32(0))
	return unit
}

func moveToHomeMonsterTestObject544950(t *testing.T) *Object {
	t.Helper()
	unit := moveToMonsterTestObject5443F0(t)
	unit.UpdateDataMonster().AIStack[0].Action = uint32(ai.ACTION_MOVE_TO_HOME)
	return unit
}

func moveToHooks5443F0(t *testing.T, events *[]ai.ActionType) monsterActionMoveToHooks5443F0 {
	t.Helper()
	return monsterActionMoveToHooks5443F0{
		frame:    func() uint32 { return 100 },
		tickRate: func() uint32 { return 30 },
		random: func(minimum, maximum int) int {
			return (minimum + maximum) / 2
		},
		moveTowardTarget:             func(*Object, types.Pointf) bool { return false },
		consumeWaypointSearchFailure: func() bool { return false },
		moveAudio:                    func(*Object) {},
		push: func(action ai.ActionType, args ...any) *AIStackItem {
			*events = append(*events, action)
			item := &AIStackItem{Action: uint32(action)}
			item.SetArgs(args...)
			return item
		},
		pop: func() int {
			*events = append(*events, ai.ACTION_INVALID)
			return 0
		},
	}
}

func TestMonsterActionMoveTo5443F0StationaryPops(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.BaseMovementSpeed = 0
	var events []ai.ActionType
	monsterActionMoveTo5443F0(unit, moveToHooks5443F0(t, &events))
	if len(events) != 1 || events[0] != ai.ACTION_INVALID {
		t.Fatalf("events = %v, want pop", events)
	}
}

func TestMonsterActionMoveTo5443F0ArrivalFacesAndPops(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	hooks.moveTowardTarget = func(got *Object, target types.Pointf) bool {
		if got != unit || target != (types.Ptf(300, 400)) {
			t.Fatalf("move target = %p/%v", got, target)
		}
		return true
	}
	monsterActionMoveTo5443F0(unit, hooks)
	if len(events) != 1 || events[0] != ai.ACTION_INVALID || unit.NextFacingDirection != DirFromVec(types.Ptf(200, 200)) {
		t.Fatalf("arrival = events %v direction %d", events, unit.NextFacingDirection)
	}
}

func TestMonsterActionMoveTo5443F0ArrivalDirectionUsesOriginalCoordinateSpills(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(math.Float32frombits(0x3e06dc5d), math.Float32frombits(0x3edff434))
	destination := types.Ptf(math.Float32frombits(0x401eb9f5), math.Float32frombits(0x40279d14))
	unit.UpdateDataMonster().AIStackHead().SetArgs(destination, uint32(0))
	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	hooks.moveTowardTarget = func(unit *Object, target types.Pointf) bool {
		return moveMonsterTowardTarget_50D5A0(unit, target, monsterMovementHooks50D5A0{
			frame: hooks.frame,
			trace: func(types.Pointf, types.Pointf, MapTraceFlags) bool {
				t.Fatal("this movement is within the original arrival distance")
				return false
			},
		})
	}
	monsterActionMoveTo5443F0(unit, hooks)
	if len(events) != 1 || events[0] != ai.ACTION_INVALID || unit.NextFacingDirection != 30 {
		t.Fatalf("arrival = events %v direction %d, want one pop and original direction 30", events, unit.NextFacingDirection)
	}
}

func TestMonsterActionMoveTo5443F0FailureStack(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	update := unit.UpdateDataMonster()
	update.DetailedPathStatus = 2
	var events []ai.ActionType
	var pushed []*AIStackItem
	hooks := moveToHooks5443F0(t, &events)
	hooks.moveTowardTarget = func(*Object, types.Pointf) bool { return true }
	hooks.push = func(action ai.ActionType, args ...any) *AIStackItem {
		events = append(events, action)
		item := &AIStackItem{Action: uint32(action)}
		item.SetArgs(args...)
		pushed = append(pushed, item)
		return item
	}
	monsterActionMoveTo5443F0(unit, hooks)
	want := []ai.ActionType{ai.DEPENDENCY_TIME, ai.ACTION_RANDOM_WALK, ai.ACTION_WAIT}
	for i := range want {
		if len(events) != len(want) || events[i] != want[i] {
			t.Fatalf("events = %v, want %v", events, want)
		}
	}
	if !update.StatusFlags.Has(object.MonStatusFrustrated) || pushed[0].ArgU32(0) != 190 || pushed[2].ArgU32(0) != 122 {
		t.Fatalf("failure state = %#x/%#v", update.StatusFlags, pushed)
	}
}

func TestMonsterActionMoveTo5443F0DefersWaypointStatusReadUntilPathStatusClears(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	update := unit.UpdateDataMonster()
	update.DetailedPathStatus = 2
	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	hooks.moveTowardTarget = func(*Object, types.Pointf) bool { return true }
	statusReads := 0
	hooks.consumeWaypointSearchFailure = func() bool {
		statusReads++
		return true
	}
	monsterActionMoveTo5443F0(unit, hooks)
	if statusReads != 0 {
		t.Fatalf("waypoint status reads = %d while detailed path status is nonzero", statusReads)
	}

	update.DetailedPathStatus = 0
	events = nil
	monsterActionMoveTo5443F0(unit, hooks)
	if statusReads != 1 {
		t.Fatalf("waypoint status reads = %d after path status cleared, want 1", statusReads)
	}
	for _, event := range events {
		if event == ai.ACTION_INVALID {
			t.Fatal("nonzero waypoint status did not suppress action pop")
		}
	}
}

func TestMonsterActionMoveTo5443F0ServerWaypointStatusIsReadAndCleared(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	s := new(Server)
	s.waypointSearchResult_834618 = monsterWaypointPathNotFound547F70
	hooks := s.monsterActionMoveToHooks5443F0(unit, nil, nil)
	if !hooks.consumeWaypointSearchFailure() {
		t.Fatal("pending waypoint failure was not reported")
	}
	if hooks.consumeWaypointSearchFailure() || s.waypointSearchResult_834618 != monsterWaypointPathOK547F70 {
		t.Fatal("waypoint status was not cleared after the first read")
	}
}

func TestMonsterActionMoveTo5443F0EscortRunBands(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	update := unit.UpdateDataMonster()
	update.StatusFlags = 0
	update.AIStackIndex = 1
	update.AIStack[0].Action = uint32(ai.ACTION_ESCORT)
	update.AIStack[1] = AIStackItem{Action: uint32(ai.ACTION_MOVE_TO)}
	update.AIStack[1].SetArgs(types.Ptf(300, 200), uint32(0))
	update.FollowRange = 10
	var events []ai.ActionType
	monsterActionMoveTo5443F0(unit, moveToHooks5443F0(t, &events))
	if !update.StatusFlags.Has(object.MonStatusRunning) {
		t.Fatal("distant escort target did not enable running")
	}
	update.AIStack[1].SetArgs(types.Ptf(110, 200), uint32(0))
	monsterActionMoveTo5443F0(unit, moveToHooks5443F0(t, &events))
	if update.StatusFlags.Has(object.MonStatusRunning) {
		t.Fatal("near escort target did not disable running")
	}
}

func TestMonsterActionMoveToHome544950UsesSharedUpdateBody(t *testing.T) {
	unit := moveToHomeMonsterTestObject544950(t)
	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	pathCalls, audioCalls := 0, 0
	hooks.moveTowardTarget = func(got *Object, target types.Pointf) bool {
		pathCalls++
		if got != unit || target != (types.Ptf(300, 400)) {
			t.Fatalf("move target = %p/%v, want %p/%v", got, target, unit, types.Ptf(300, 400))
		}
		return true
	}
	hooks.moveAudio = func(got *Object) {
		audioCalls++
		if got != unit {
			t.Fatalf("audio unit = %p, want %p", got, unit)
		}
	}

	if monsterActionMoveTo5443F0(unit, hooks) {
		t.Fatal("ACTION_MOVE_TO wrapper admitted ACTION_MOVE_TO_HOME")
	}
	if !monsterActionMoveToHome544950(unit, hooks) {
		t.Fatal("ACTION_MOVE_TO_HOME update was not handled")
	}
	if pathCalls != 1 || audioCalls != 1 || len(events) != 1 || events[0] != ai.ACTION_INVALID {
		t.Fatalf("calls/events = path:%d audio:%d events:%v", pathCalls, audioCalls, events)
	}
	if unit.NextFacingDirection != DirFromVec(types.Ptf(200, 200)) {
		t.Fatalf("arrival direction = %d", unit.NextFacingDirection)
	}
}

func TestMonsterActionMoveToHome544950RejectsInvalidAdmission(t *testing.T) {
	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	for _, unit := range []*Object{
		nil,
		{},
		{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(new(MonsterUpdateData))},
	} {
		if monsterActionMoveToHome544950(unit, hooks) {
			t.Fatalf("invalid unit %#v was handled", unit)
		}
	}
	unit := moveToHomeMonsterTestObject544950(t)
	unit.UpdateDataMonster().AIStack[0].Action = uint32(ai.ACTION_GUARD)
	if monsterActionMoveToHome544950(unit, hooks) {
		t.Fatal("wrong stack head was handled")
	}
	hooks.pop = nil
	unit.UpdateDataMonster().AIStack[0].Action = uint32(ai.ACTION_MOVE_TO_HOME)
	if monsterActionMoveToHome544950(unit, hooks) {
		t.Fatal("missing required runtime hook was handled")
	}
	if len(events) != 0 {
		t.Fatalf("invalid admission emitted events: %v", events)
	}
}

func TestMonsterActionMoveToHome544950PreservesNativeObjectPointer(t *testing.T) {
	unit := moveToHomeMonsterTestObject544950(t)
	want := uintptr(unsafe.Pointer(unit))
	if unsafe.Sizeof(uintptr(0)) == 8 && want <= uintptr(^uint32(0)) {
		t.Fatalf("unit pointer = %#x, want value above PE32 range", want)
	}
	update := unit.UpdateDataMonster()
	update.StatusFlags = 0
	s := new(Server)
	s.MonsterActionRunStart534750(unit)
	if !update.StatusFlags.Has(object.MonStatusRunning) {
		t.Fatal("MOVE_TO_HOME start did not enable running")
	}

	var events []ai.ActionType
	hooks := moveToHooks5443F0(t, &events)
	hooks.moveTowardTarget = func(got *Object, target types.Pointf) bool {
		if uintptr(unsafe.Pointer(got)) != want {
			t.Fatalf("path unit = %#x, want %#x", uintptr(unsafe.Pointer(got)), want)
		}
		return false
	}
	hooks.moveAudio = func(got *Object) {
		if uintptr(unsafe.Pointer(got)) != want {
			t.Fatalf("audio unit = %#x, want %#x", uintptr(unsafe.Pointer(got)), want)
		}
	}
	if !monsterActionMoveToHome544950(unit, hooks) {
		t.Fatal("native-width MOVE_TO_HOME unit was not handled")
	}
	s.MonsterActionRunEnd534780(unit)
	if update.StatusFlags.Has(object.MonStatusRunning) {
		t.Fatal("MOVE_TO_HOME end/cancel did not disable running")
	}
}
