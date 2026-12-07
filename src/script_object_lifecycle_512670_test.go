package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type classicObjectLifecycleFixture struct {
	engine  *Server
	objects map[string]*server.Object
}

func newClassicObjectLifecycleFixture(t *testing.T) *classicObjectLifecycleFixture {
	t.Helper()
	engine := scriptNSRoamFlagServer515C80(t)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	engine.SetFrame(932)
	engine.MapGroups.Init()
	t.Cleanup(engine.MapGroups.Free)
	registerClassicMapTargetTestGroups(t, engine, []classicMapTargetTestGroup{
		{77, server.MapGroupGroups, "Mixed", []uint32{13, 8, 0x80000001, 11}},
		{8, server.MapGroupObjects, "Repeated", []uint32{41, 88, 42, 41}},
		{11, server.MapGroupObjects, "Second", []uint32{42}},
		{13, server.MapGroupWaypoints, "Waypoints", []uint32{41}},
		{16, server.MapGroupGroups, "Empty", nil},
		{17, server.MapGroupObjects, "First", []uint32{41}},
		{18, server.MapGroupGroups, "StartsEmpty", []uint32{16, 888, 8}},
		{0x80000001, server.MapGroupWalls, "Walls", []uint32{11}},
		{0x80000002, server.MapGroupObjects, "HighIndex", []uint32{42}},
	})
	if !engine.Objs.InitHigh(8) {
		t.Fatal("initialize object allocator")
	}
	t.Cleanup(engine.Objs.FreeObjects)
	f := &classicObjectLifecycleFixture{engine: engine, objects: make(map[string]*server.Object)}
	var previous *server.Object
	for _, item := range []struct {
		name     string
		extent   uint32
		scriptID int32
	}{
		{"destroyed", 41, 90}, {"first", 41, 21}, {"second", 42, 22}, {"collision", 999, 77},
		{"proxy", 91, 223}, {"owner", 92, 224}, {"player", 93, 225}, {"other_player", 94, 226},
	} {
		unit := engine.Objs.NewObject(&server.ObjectType{})
		if unit == nil {
			t.Fatal("allocate script object")
		}
		unit.Extent, unit.ScriptIDVal, unit.ObjClass = item.extent, item.scriptID, object.ClassClientPersist
		f.objects[item.name] = unit
		if previous == nil {
			engine.Objs.List = unit
		} else {
			previous.ObjNext = unit
		}
		previous = unit
	}
	f.objects["first"].ObjClass = object.ClassImmobile | object.ClassReadable // Exercises NoCollide and sync for all recipients.
	t.Cleanup(func() {
		engine.Objs.List, engine.Objs.PendingDeletionList = nil, nil
		legacy.ClearScriptObjectCache_511E20()
	})
	return f
}

func (f *classicObjectLifecycleFixture) run(t *testing.T, builtin asm.Builtin, handle uint32) uint32 {
	t.Helper()
	legacy.ClearScriptObjectCache_511E20()
	f.engine.Objs.PendingDeletionList = nil
	for _, unit := range f.objects {
		unit.ObjFlags = 0
		unit.DeletionMarkedFrame, unit.NextPendingDeletion = 172, nil
		unit.PendingSyncMask = 0xa5b6789c
		for i := range unit.RecipientSyncFlags {
			unit.RecipientSyncFlags[i] = 0x12300000 + uint32(i)
		}
	}
	f.objects["destroyed"].ObjFlags = object.FlagDestroyed
	f.objects["first"].ObjFlags = object.FlagNoCollide
	f.objects["second"].ObjFlags = object.FlagEnabled
	returnWords := 0
	if builtin == asm.BuiltinIsObjectOn {
		returnWords = 1
	}
	vm := &f.engine.Server.NoxScriptVM
	raw := classicBuiltinTestProgram("ObjectLifecycleProbe", "", builtin, returnWords, handle)
	if err := vm.ReadScript(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		for vm.OperandStackDepth() != 0 {
			vm.PopU32()
		}
	}()
	const sentinel uint32 = 0xaabbccdd
	vm.PushU32(sentinel)
	if err := vm.CallByIndex(0, f.objects["proxy"], f.objects["destroyed"]); err != nil {
		t.Fatal(err)
	}
	if depth := vm.OperandStackDepth(); depth != returnWords+1 {
		t.Fatalf("operand stack depth = %d, want %d", depth, returnWords+1)
	}
	var result uint32
	if returnWords != 0 {
		result = vm.PopU32()
	}
	if word := vm.PopU32(); word != sentinel {
		t.Fatalf("previous operand changed to %#08x, want %#08x", word, sentinel)
	}
	return result
}

func TestClassicScriptObjectGroupLifecycleUsesRawGroupIndex(t *testing.T) {
	f := newClassicObjectLifecycleFixture(t)
	first, second := f.objects["first"], f.objects["second"]
	for _, tc := range []struct {
		name           string
		builtin        asm.Builtin
		group          uint32
		flags          [2]object.Flags
		deleteSelected bool
	}{
		{"mixed-enable", asm.BuiltinObjectGroupOn, 77, [2]object.Flags{object.FlagEnabled, object.FlagEnabled}, false},
		{"mixed-disable", asm.BuiltinObjectGroupOff, 77, [2]object.Flags{object.FlagNoCollide, 0}, false},
		{"empty-child-then-repeat", asm.BuiltinObjectGroupToggle, 18, [2]object.Flags{object.FlagNoCollide, 0}, false},
		{"high-bit-index", asm.BuiltinObjectGroupToggle, 0x80000002, [2]object.Flags{object.FlagNoCollide, 0}, false},
		{"mixed-delete", asm.BuiltinGroupDelete, 77, [2]object.Flags{object.FlagNoCollide | object.FlagDestroyed, object.FlagEnabled | object.FlagDestroyed}, true},
		{"empty-delete", asm.BuiltinGroupDelete, 16, [2]object.Flags{object.FlagNoCollide, object.FlagEnabled}, false},
		{"missing-delete", asm.BuiltinGroupDelete, 1200, [2]object.Flags{object.FlagNoCollide, object.FlagEnabled}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.run(t, tc.builtin, tc.group)
			if got := [2]object.Flags{first.ObjFlags, second.ObjFlags}; got != tc.flags {
				t.Errorf("member flags = %#x, want %#x", got, tc.flags)
			}
			if collision := f.objects["collision"]; collision.ObjFlags != 0 || collision.DeletionMarkedFrame != 172 {
				t.Error("operation changed an unrelated object whose script ID equals the group index")
			}
			head := f.engine.Objs.PendingDeletionList
			if tc.deleteSelected {
				if head != second || second.NextPendingDeletion != first || first.NextPendingDeletion != nil ||
					first.DeletionMarkedFrame != 932 || second.DeletionMarkedFrame != 932 {
					t.Error("members were not queued once each in the order visited")
				}
			} else if head != nil {
				t.Error("unexpected pending deletion")
			}
		})
	}
}

func TestClassicScriptFrozenOnlyAcceptsOne(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	target := &server.Object{ScriptIDVal: 21, ObjFlags: object.FlagEnabled}
	world.Objs.List = target
	for _, tc := range []struct {
		selector uint32
		frozen   bool
	}{
		{1, true},
		{2, false},
		{1, true},
		{0x80000001, false},
		{1, true},
		{0, false},
	} {
		runClassicMapTargetBuiltin(t, world, "Freeze", "", asm.BuiltinFrozen, 0, 21, tc.selector)
		want := object.FlagEnabled
		if tc.frozen {
			want |= object.FlagNoUpdate
		}
		if target.ObjFlags != want {
			t.Fatalf("Frozen selector %#x produced flags %#x, want %#x", tc.selector, target.ObjFlags, want)
		}
	}
}
