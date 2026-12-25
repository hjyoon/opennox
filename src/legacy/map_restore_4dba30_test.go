package legacy

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

type savedMapScript = NoxScript

type savedMapActivatorSpy struct {
	savedMapScript
	passes int
}

func (s *savedMapActivatorSpy) ActResolveObjs() { s.passes++ }

type savedMapRestoreFixture struct {
	Server
	world  *server.Server
	script savedMapActivatorSpy
}

func (s *savedMapRestoreFixture) S() *server.Server     { return s.world }
func (s *savedMapRestoreFixture) NoxScriptC() NoxScript { return &s.script }

func TestSavedMapObjectRestoreRequiresExactFlag(t *testing.T) {
	active, owner := mapItemFlagTestWorlds(t)
	previousRestore, previousClock := activeSoloMapRestore, Nox_ticks_reset_416D40
	t.Cleanup(func() {
		activeSoloMapRestore, Nox_ticks_reset_416D40 = previousRestore, previousClock
	})
	activeRestore, state := SoloMapRestoreInWorld(active), SoloMapRestoreInWorld(owner)
	activeRestore.Pending_751F44 = 1
	owner.Players.ResetInd(server.HostPlayerIndex).PlayerUnit = new(server.Object)
	clockResets := 0
	Nox_ticks_reset_416D40 = func() { clockResets++ }
	for _, flag := range []int32{0, 1, 2, -1, -2147483648} {
		world := &savedMapRestoreFixture{world: owner}
		state.Pending_751F44, state.CleanupMigratingCreatures_751F6C = flag, 1
		RestoreSavedMapObjects_4DBA30(world, flag)
		if world.script.passes != bool2int(flag == 1) {
			t.Errorf("restore flag %d ran %d object-link passes", flag, world.script.passes)
		}
		if state.Pending_751F44 != 0 || state.CleanupMigratingCreatures_751F6C != 0 || activeRestore.Pending_751F44 != 1 {
			t.Errorf("restore flag %d left the wrong states: %+v active / %+v owner", flag, *activeRestore, *state)
		}
	}
	if clockResets != 5 {
		t.Errorf("clock reset %d times, want 5", clockResets)
	}
}

func TestMapRestoreObjects4DBA30NativeBranchesAndCachedSuccessors(t *testing.T) {
	playerUnit := &server.Object{ScriptIDVal: 1}
	marker := &server.Object{TypeInd: 9, ScriptIDVal: 77, WorldPosition: types.Ptf(12, 34)}
	monsterData := new(server.MonsterUpdateData)
	monster := &server.Object{ScriptIDVal: 2, ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(monsterData)}
	elevatorData := &server.ElevatorUpdateData{PlatformHeight: 1}
	elevator := &server.Object{ScriptIDVal: 3, ObjClass: object.ClassElevator, UpdateData: unsafe.Pointer(elevatorData)}
	shaft := &server.Object{ScriptIDVal: 4, ObjClass: object.ClassElevatorShaft}
	doorData := &server.DoorUpdateData{TargetDirection: 3, CurrentDirection: 2}
	door := &server.Object{ScriptIDVal: 5, ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(doorData)}
	stillDoorData := &server.DoorUpdateData{TargetDirection: 6, CurrentDirection: 6}
	stillDoor := &server.Object{ScriptIDVal: 6, ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(stillDoorData)}
	marker.ObjNext = monster
	monster.ObjNext = elevator
	elevator.ObjNext = shaft
	shaft.ObjNext = door
	door.ObjNext = stillDoor

	var events []string
	markerType := uint32(9)
	mapRestoreObjects4DBA30(marker, &markerType, mapRestoreObjectsHooks4DBA30{
		playerUnit: func() *server.Object { return playerUnit },
		moveToMarker: func(gotPlayer, gotMarker *server.Object) {
			if gotPlayer != playerUnit || gotMarker != marker {
				t.Fatalf("move args = %p/%p", gotPlayer, gotMarker)
			}
			events = append(events, "move")
		},
		delayedDelete: func(obj *server.Object) {
			events = append(events, fmt.Sprintf("delete:%d", obj.ScriptIDVal))
			obj.ObjNext = nil
		},
		resolveMonster: func(obj *server.Object) {
			events = append(events, fmt.Sprintf("monster:%d", obj.ScriptIDVal))
		},
		needSync: func(obj *server.Object) {
			events = append(events, fmt.Sprintf("sync:%d", obj.ScriptIDVal))
		},
		addUpdatable: func(obj *server.Object) {
			events = append(events, fmt.Sprintf("update:%d", obj.ScriptIDVal))
		},
		elevatorLink: func(obj *server.Object) *server.Object {
			if obj == shaft {
				return elevator
			}
			return nil
		},
	})
	want := []string{"move", "delete:0", "monster:2", "sync:3", "sync:4", "update:5"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if playerUnit.ScriptIDVal != 77 || marker.ScriptIDVal != 0 {
		t.Fatalf("script IDs = player %d marker %d", playerUnit.ScriptIDVal, marker.ScriptIDVal)
	}
}

func TestMapRestoreObjects4DBA30PreservesClassPriority(t *testing.T) {
	update := &server.ElevatorUpdateData{PlatformHeight: 0}
	hybrid := &server.Object{ObjClass: object.ClassElevator | object.ClassDoor, UpdateData: unsafe.Pointer(update)}
	called := false
	markerType := uint32(99)
	mapRestoreObjects4DBA30(hybrid, &markerType, mapRestoreObjectsHooks4DBA30{
		playerUnit:     func() *server.Object { return &server.Object{} },
		resolveMonster: func(*server.Object) {},
		needSync:       func(*server.Object) { t.Fatal("inactive elevator requested sync") },
		addUpdatable:   func(*server.Object) { called = true },
		elevatorLink:   func(*server.Object) *server.Object { return nil },
	})
	if called {
		t.Fatal("Door branch ran after the higher-priority Elevator branch")
	}
}

func TestMapRestoreMarkerRereadsPlayerUnit4DBAD3(t *testing.T) {
	initial := &server.Object{ScriptIDVal: 1}
	replacement := &server.Object{ScriptIDVal: 2}
	marker := &server.Object{TypeInd: 9, ScriptIDVal: 77}
	player := &server.Player{PlayerUnit: initial}
	deleted := false
	markerType := uint32(9)
	mapRestoreObjects4DBA30(marker, &markerType, mapRestoreObjectsHooks4DBA30{
		playerUnit: func() *server.Object { return player.PlayerUnit },
		moveToMarker: func(unit, destination *server.Object) {
			if unit != initial || destination != marker {
				t.Fatalf("move arguments = %p/%p", unit, destination)
			}
			player.PlayerUnit = replacement
			marker.ScriptIDVal = 78
		},
		delayedDelete: func(obj *server.Object) {
			deleted = obj == marker && obj.ScriptIDVal == 0
		},
	})
	if initial.ScriptIDVal != 1 || replacement.ScriptIDVal != 78 || !deleted {
		t.Fatalf("script IDs = initial %d replacement %d, marker deleted=%t", initial.ScriptIDVal, replacement.ScriptIDVal, deleted)
	}
}

func TestMapRestoreObjectsRereadsMarkerType4DBAAC(t *testing.T) {
	player := &server.Object{}
	first := &server.Object{TypeInd: 9, ScriptIDVal: 91}
	second := &server.Object{TypeInd: 10, ScriptIDVal: 92}
	first.ObjNext = second
	markerType := uint32(9)
	mapRestoreObjects4DBA30(first, &markerType, mapRestoreObjectsHooks4DBA30{
		playerUnit: func() *server.Object { return player },
		moveToMarker: func(*server.Object, *server.Object) {
			markerType = 10
		},
		delayedDelete: func(*server.Object) {},
	})
	if player.ScriptIDVal != 92 || first.ScriptIDVal != 0 || second.ScriptIDVal != 0 {
		t.Fatalf("script IDs = player %d, markers %d and %d", player.ScriptIDVal, first.ScriptIDVal, second.ScriptIDVal)
	}
}

func TestMapRestoreCleanup4DBA30NativeLists(t *testing.T) {
	glyph := &server.Object{TypeInd: 17, ScriptIDVal: 11}
	otherItem := &server.Object{TypeInd: 18, ScriptIDVal: 12}
	laterGlyph := &server.Object{TypeInd: 19, ScriptIDVal: 13}
	glyph.InvNextItem = otherItem
	otherItem.InvNextItem = laterGlyph
	migrating := &server.Object{
		ScriptIDVal:  20,
		ObjClass:     object.ClassMonster,
		ObjSubClass:  object.SubClass(0x2000),
		InvFirstItem: glyph,
	}
	negative := &server.Object{ScriptIDVal: 21, ObjFlags: object.Flags(0x80000000)}
	ordinary := &server.Object{ScriptIDVal: 22}
	migrating.ObjNext = negative
	negative.ObjNext = ordinary
	pixie := &server.Object{ScriptIDVal: 30}
	notPixie := &server.Object{ScriptIDVal: 31}
	pixie.ObjNext = notPixie

	var deleted []int32
	glyphType := uint32(17)
	mapRestoreCleanup4DBA30(migrating, &glyphType, mapRestoreCleanupHooks4DBA30{
		isOfflineMigratingMonster: func(obj *server.Object) bool {
			return obj == migrating || obj == negative
		},
		firstMissile: func() *server.Object { return pixie },
		isCoopPlayerPixie: func(obj *server.Object) bool {
			return obj == pixie
		},
		delayedDelete: func(obj *server.Object) {
			deleted = append(deleted, obj.ScriptIDVal)
			if obj == glyph {
				glyphType = 19
			}
			obj.ObjNext = nil
			obj.InvNextItem = nil
		},
	})
	want := []int32{11, 13, 20, 30}
	if !reflect.DeepEqual(deleted, want) {
		t.Fatalf("deleted = %v, want %v", deleted, want)
	}
}

func TestMapRestoreCleanupReadsMissilesAfterActiveObjects4DBCAA(t *testing.T) {
	active := &server.Object{ScriptIDVal: 20}
	oldMissile := &server.Object{ScriptIDVal: 30}
	newMissile := &server.Object{ScriptIDVal: 40}
	firstMissile := oldMissile
	var deleted []int32
	glyphType := uint32(17)
	mapRestoreCleanup4DBA30(active, &glyphType, mapRestoreCleanupHooks4DBA30{
		isOfflineMigratingMonster: func(obj *server.Object) bool { return obj == active },
		firstMissile:              func() *server.Object { return firstMissile },
		isCoopPlayerPixie:         func(*server.Object) bool { return true },
		delayedDelete: func(obj *server.Object) {
			deleted = append(deleted, obj.ScriptIDVal)
			if obj == active {
				firstMissile = newMissile
			}
		},
	})
	if want := []int32{20, 40}; !reflect.DeepEqual(deleted, want) {
		t.Fatalf("deleted = %v, want %v", deleted, want)
	}
}

func TestMapRestoreOwned4DBA30Notifications(t *testing.T) {
	nonMonster := &server.Object{ScriptIDVal: 1}
	summonedData := &server.MonsterUpdateData{StatusFlags: object.MonStatusSummoned}
	summoned := &server.Object{
		ScriptIDVal: 2,
		ObjClass:    object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterMonitor),
		UpdateData: unsafe.Pointer(summonedData),
	}
	monitor := &server.Object{
		ScriptIDVal: 3,
		ObjClass:    object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterMonitor),
	}
	ordinaryData := new(server.MonsterUpdateData)
	ordinary := &server.Object{ScriptIDVal: 4, ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(ordinaryData)}
	nonMonster.OwnedNext = summoned
	summoned.OwnedNext = monitor
	monitor.OwnedNext = ordinary

	player := &server.Player{PlayerInd: 0xfe}
	var events []string
	mapRestoreOwned4DBA30(player, nonMonster, mapRestoreOwnedHooks4DBA30{
		reportAcquire: func(ind byte, obj *server.Object) {
			events = append(events, fmt.Sprintf("acquire:%02x:%d", ind, obj.ScriptIDVal))
			player.PlayerInd = 0xfd
		},
		monitor: func(ind byte, obj *server.Object) {
			events = append(events, fmt.Sprintf("monitor:%02x:%d", ind, obj.ScriptIDVal))
			player.PlayerInd = 0xfc
		},
		markMinimap: func(ind byte, obj *server.Object) {
			events = append(events, fmt.Sprintf("mark:%02x:%d", ind, obj.ScriptIDVal))
		},
	})
	want := []string{"acquire:fe:2", "mark:fd:2", "monitor:fd:3", "mark:fc:3"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}
