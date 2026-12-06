package opennox

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newClassicScriptMoverFixture(t *testing.T, capacity int, targetExtent uint32) *classicScriptOwnershipFixture {
	t.Helper()
	f := newClassicScriptOwnershipFixtureWithSpareObjects(t, capacity)
	registerClassicMapTargetTestGroups(t, f.engine, []classicMapTargetTestGroup{
		{21, server.MapGroupGroups, "MissingThenObjects", []uint32{1888, 12, 8}},
		{22, server.MapGroupGroups, "WaypointsThenObjects", []uint32{13, 8}},
	})
	for index, name := range []string{"destroyed", "first", "second", "parent_a", "parent_b", "ancestor", "unowned", "matching_extent"} {
		unit := f.objects[name]
		unit.WorldPosition = types.Ptf(300.5+float32(index)*11.25, -400.25-float32(index)*17.5)
		unit.ObjFlags |= object.FlagActive
	}
	const loneWaypoint = 0x80000007
	f.engine.WPs.List = &server.Waypoint{
		Index: loneWaypoint, WorldPosition: types.Ptf(280.25, -310.5),
		WpNext: &server.Waypoint{Index: loneWaypoint + 1, WorldPosition: types.Ptf(-681.25, 219.125), LinkCount: 1},
	}
	f.engine.FreeObjectTypes()
	speed := 60
	if err := f.engine.Types.ReadObjectType(&things.Thing{
		Name: "Mover", Class: []things.Class{"SIMPLE"}, Flags: []things.Flag{"NO_COLLIDE", "EDIT_VISIBLE"},
		Speed: &speed, Extent: things.Circle{R: 12}, OnUpdate: &things.ProcFunc{Name: "MoverUpdate"},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.engine.FreeObjectTypes)
	updateTemplate := (*server.MoverUpdateData)(f.engine.Types.ByID("Mover").UpdateData)
	updateTemplate.MovementState = 0xef
	updateTemplate.StartWaypointIndex = 0x55667788
	updateTemplate.SpeedUnitsBits = math.Float32frombits(0x11223344)
	updateTemplate.TargetExtent = targetExtent
	f.engine.Objs.SetLastObjectScriptID(0x1201)
	t.Cleanup(func() {
		for mover := f.engine.Objs.Pending; mover != nil; mover = mover.ObjNext {
			legacy.RemoveUnitCollision_511810(mover)
		}
	})
	return f
}

func invokeClassicScriptMover(t *testing.T, f *classicScriptOwnershipFixture, builtin asm.Builtin, args ...uint32) []uint32 {
	t.Helper()
	returnWords := 0
	if builtin == asm.BuiltinCreateMover {
		returnWords = 1
	}
	vm := &f.engine.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(classicBuiltinTestProgram("MoverProbe", "", builtin, returnWords, args...))); err != nil {
		t.Fatal(err)
	}
	boundBuiltin := vm.CallBuiltinNative
	defer func() { vm.CallBuiltinNative = boundBuiltin }()
	var result []uint32
	vm.CallBuiltinNative = func(op asm.Builtin) error {
		if err := boundBuiltin(op); err != nil {
			return err
		}
		if depth := vm.OperandStackDepth(); depth != returnWords+1 {
			t.Fatalf("builtin left %d stack words, want %d", depth, returnWords+1)
		}
		if returnWords != 0 {
			word := vm.PopU32()
			result = append(result, word)
			vm.PushU32(word)
		}
		return nil
	}
	const sentinel = 0xaabbccdd
	vm.PushU32(sentinel)
	if err := vm.CallByIndex(0, f.objects["parent_a"], f.objects["destroyed"]); err != nil {
		t.Fatal(err)
	}
	if returnWords != 0 && vm.PopU32() != result[0] {
		t.Fatal("script did not return the mover ID")
	}
	if depth := vm.OperandStackDepth(); depth != 1 || vm.PopU32() != sentinel {
		t.Fatal("mover builtin changed the prior operand stack")
	}
	return result
}

func TestClassicCreateMoverUsesOriginalSpeedAndWaypointWords(t *testing.T) {
	for _, tc := range []struct {
		name        string
		waypoint    uint32
		inputSpeed  float32
		speedWord   int32
		routeState  uint8
		actualSpeed float32
	}{
		{"fractional speed", 0x80000007, 27.875, 27, 1, 6.75},
		{"missing waypoint", 1200, -45.625, -45, 3, 1.875},
		{"low dword", 0x80000008, 0x1p32 + 512, 512, 1, 128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newClassicScriptMoverFixture(t, 1, 41)
			if got := invokeClassicScriptMover(t, f, asm.BuiltinCreateMover, 21, tc.waypoint, math.Float32bits(tc.inputSpeed)); !slices.Equal(got, []uint32{0x1201}) {
				t.Fatalf("mover script ID = %v, want 0x1201", got)
			}
			mover, target := f.engine.Objs.Pending, f.objects["first"]
			if mover == nil || mover.MoverTarget() != target || mover.Pos() != target.Pos() ||
				mover.HorizontalVelocity != (types.Pointf{}) || f.engine.Objs.UpdatableList != mover {
				t.Fatal("mover was not placed and scheduled at its target")
			}
			update := mover.UpdateDataMover()
			if update.MovementState != 0 || uint32(update.StartWaypointIndex) != tc.waypoint || int32(math.Float32bits(update.SpeedUnitsBits)) != tc.speedWord {
				t.Errorf("mover record = %+v, want state 0, waypoint %#x and speed word %d", update, tc.waypoint, tc.speedWord)
			}
			f.engine.MoverUpdate54F740(mover, server.MoverUpdateRuntime54F740{Move: func(unit *server.Object, position types.Pointf) {
				if unit != mover || position != target.Pos() {
					t.Fatalf("unexpected mover relocation to %v", position)
				}
			}})
			if update.MovementState != tc.routeState || mover.BaseMovementSpeed != tc.actualSpeed || mover.MovementSpeed != tc.actualSpeed {
				t.Fatalf("mover starts in state %d at %g/%g, want %d at %g", update.MovementState,
					mover.BaseMovementSpeed, mover.MovementSpeed, tc.routeState, tc.actualSpeed)
			}
		})
	}
}

func TestClassicGroupCreateMoverTraversesMixedGroupInOrder(t *testing.T) {
	f := newClassicScriptMoverFixture(t, 2, 0)
	invokeClassicScriptMover(t, f, asm.BuiltinGroupCreateMover, 22, 1875, math.Float32bits(19.5))
	pending, updatable := f.engine.Objs.Pending, f.engine.Objs.UpdatableList
	for i, name := range []string{"second", "first"} {
		if pending == nil || pending != updatable || pending.MoverTarget() != f.objects[name] || pending.ScriptID() != 0x1202-i {
			t.Fatalf("missing or out-of-order mover for %s", name)
		}
		if update := pending.UpdateDataMover(); update.StartWaypointIndex != 1875 || math.Float32bits(update.SpeedUnitsBits) != 19 || update.TargetExtent != 0 {
			t.Fatalf("group mover %s record = %+v", name, update)
		}
		pending, updatable = pending.ObjNext, updatable.UpdatableNext
	}
	if pending != nil || updatable != nil {
		t.Fatal("unexpected additional mover after the allocator filled")
	}
}
