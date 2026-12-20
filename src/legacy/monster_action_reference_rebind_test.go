package legacy

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMonsterActionReferenceRestoreOriginal52BAF0(t *testing.T) {
	const scriptID, waypointIndex = 81, 109
	owner, update := newMonsterActionDataTestObject(t)
	world := owner.Server()
	target, freeTarget := alloc.NewHigh(server.Object{})
	t.Cleanup(freeTarget)
	target.ScriptIDVal = scriptID
	waypoint, freeWaypoint := alloc.NewHigh(server.Waypoint{})
	t.Cleanup(freeWaypoint)
	waypoint.Index = waypointIndex
	zeroObject := &server.Object{ObjNext: target}
	zeroWaypoint := &server.Waypoint{WpNext: waypoint}
	world.Objs.List = zeroObject
	world.WPs.List = zeroWaypoint
	world.WPs.Pending = &server.Waypoint{Index: waypointIndex}
	if world.ObjectByScriptID4ECF10(0) != zeroObject || world.WPs.ByInd(0) != zeroWaypoint {
		t.Fatal("missing controls for detecting an unintended zero-ID lookup")
	}
	objectPtr, waypointPtr := uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(waypoint))
	if unsafe.Sizeof(uintptr(0)) > 4 && (uint64(objectPtr) <= math.MaxUint32 || uint64(waypointPtr) <= math.MaxUint32) {
		t.Fatal("native fixtures must exercise references above 4 GiB")
	}

	type restoreRoute struct {
		name    string
		raw     bool
		restore func(*server.MonsterActionRefs)
	}
	routes := []restoreRoute{
		{name: "typed map load", restore: func(refs *server.MonsterActionRefs) {
			owner.StoreMonsterActionRefs(refs)
			restoreMonsterMapReferences4DBAFB(owner)
		}},
		{name: "raw action slots", raw: true, restore: func(*server.MonsterActionRefs) {
			resolveMonsterActionRefs52BAF0(owner, nil)
		}},
	}
	if cgoABIPointerSize == 4 {
		routes = append(routes, restoreRoute{name: "PE32 map load", raw: true, restore: func(*server.MonsterActionRefs) {
			restoreMonsterMapReferences4DBAFB(owner)
		}})
	}
	args := [4]uintptr{0x3f800000, 0x40200000, 0x40800000, 0xdb000008}
	for action, kinds := range originalMonsterActionArguments(t) {
		for _, head := range []int{0, len(update.AIStack) - 1} {
			for _, input := range []struct {
				name  string
				objID int32
				wpInd uint32
				found bool
			}{
				{name: "present", objID: scriptID, wpInd: waypointIndex, found: true},
				{name: "missing", objID: 204, wpInd: 208},
				{name: "empty"},
			} {
				t.Run(fmt.Sprintf("action-%d/head-%d/%s", action, head, input.name), func(t *testing.T) {
					for _, route := range routes {
						*update = server.MonsterUpdateData{AIStackIndex: int8(head)}
						for i := range update.AIStack {
							update.AIStack[i] = server.AIStackItem{Args: args, Started: uint32(0x105 + i)}
						}
						item := &update.AIStack[head]
						item.Action = uint32(action)
						want := update.AIStack
						refs := new(server.MonsterActionRefs)
						for i, kind := range kinds {
							slot := 2 * i
							switch kind {
							case 1:
								refs.AIObjects[head][i] = input.objID
								if route.raw {
									item.Args[slot] = uintptr(uint32(input.objID))
								}
								want[head].Args[slot] = 0
								if input.found {
									want[head].Args[slot] = objectPtr
								}
							case 2:
								refs.AIWaypoints[head][i] = input.wpInd
								if route.raw {
									item.Args[slot] = uintptr(input.wpInd)
								}
								want[head].Args[slot] = 0
								if input.found {
									want[head].Args[slot] = waypointPtr
								}
							}
						}
						route.restore(refs)
						if update.AIStack != want {
							t.Errorf("%s restored action = %#v, want %#v with other entries preserved", route.name, *item, want[head])
						}
						if owner.TakeMonsterActionRefs() != nil {
							t.Errorf("%s left pending references after resolution", route.name)
						}
					}
				})
			}
		}
	}
}

func TestMonsterActionReferenceRestoreSkipsMarkedAndEmptyStacks(t *testing.T) {
	owner, update := newMonsterActionDataTestObject(t)
	stackItem := server.AIStackItem{Action: uint32(ai.ACTION_FACE_OBJECT), Args: [4]uintptr{81, 7, 8, 9}, Started: 11}
	for _, test := range []struct {
		flags object.Flags
		head  int8
	}{
		{flags: object.FlagMarked, head: 0},
		{head: -1},
	} {
		owner.ObjFlags = test.flags
		update.AIStackIndex = test.head
		update.AIStack[0] = stackItem
		refs := new(server.MonsterActionRefs)
		refs.AIObjects[0][0] = 81
		owner.StoreMonsterActionRefs(refs)
		restoreMonsterMapReferences4DBAFB(owner)
		if update.AIStack[0] != stackItem {
			t.Fatalf("restored an inactive action: flags=%v, head=%d, item=%+v", test.flags, test.head, update.AIStack[0])
		}
	}
}
