package opennox

import (
	"bytes"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type classicScriptOwnershipFixture struct {
	engine  *Server
	objects map[string]*server.Object
}

func newClassicScriptOwnershipFixture(t *testing.T) *classicScriptOwnershipFixture {
	t.Helper()
	return newClassicScriptOwnershipFixtureWithSpareObjects(t, 0)
}

func newClassicScriptOwnershipFixtureWithSpareObjects(t *testing.T, spareObjects int) *classicScriptOwnershipFixture {
	t.Helper()
	engine := scriptNSRoamFlagServer515C80(t)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	engine.MapGroups.Init()
	t.Cleanup(engine.MapGroups.Free)
	registerClassicMapTargetTestGroups(t, engine, []classicMapTargetTestGroup{
		{8, server.MapGroupObjects, "Targets", []uint32{41, 0xdeadbeef, 42, 41, 43}},
		{9, server.MapGroupObjects, "Parents", []uint32{61, 62}},
		{10, server.MapGroupGroups, "Nested", []uint32{8, 9}},
		{11, server.MapGroupObjects, "Ancestor", []uint32{63}},
		{12, server.MapGroupGroups, "Empty", nil},
		{13, server.MapGroupWaypoints, "Waypoints", []uint32{61}},
		{14, server.MapGroupGroups, "NestedNoExtent", []uint32{17}},
		{15, server.MapGroupObjects, "ParentA", []uint32{61}},
		{16, server.MapGroupObjects, "ParentB", []uint32{62}},
		{17, server.MapGroupObjects, "ChildGroup", []uint32{61}},
		{18, server.MapGroupObjects, "MixedParents", []uint32{61, 64}},
		{19, server.MapGroupObjects, "AbsentMembers", []uint32{0xdeadbeef, 43}},
		{20, server.MapGroupObjects, "Unowned", []uint32{64}},
		{0x80000100, server.MapGroupObjects, "HighParent", []uint32{62}},
		{0x80000101, server.MapGroupObjects, "HighTarget", []uint32{42}},
	})
	if !engine.Objs.InitHigh(8 + spareObjects) {
		t.Fatal("initialize ownership test object allocator")
	}
	t.Cleanup(engine.Objs.FreeObjects)
	f := &classicScriptOwnershipFixture{engine: engine, objects: make(map[string]*server.Object)}
	var previous *server.Object
	for _, item := range []struct {
		name     string
		extent   uint32
		scriptID int32
	}{
		{"destroyed", 43, 90}, {"first", 41, 21}, {"second", 42, 22}, {"parent_a", 61, 61},
		{"parent_b", 62, 62}, {"ancestor", 63, 63}, {"unowned", 64, 64}, {"matching_extent", 8, 424},
	} {
		unit := engine.Objs.NewObject(&server.ObjectType{})
		if unit == nil {
			t.Fatal("allocate ownership test object")
		}
		unit.ObjClass, unit.Extent, unit.ScriptIDVal = object.ClassClientPersist, item.extent, item.scriptID
		f.objects[item.name] = unit
		if previous == nil {
			engine.Objs.List = unit
		} else {
			previous.ObjNext = unit
		}
		previous = unit
	}
	f.objects["destroyed"].ObjFlags = object.FlagDestroyed
	t.Cleanup(func() {
		engine.Objs.List = nil
		legacy.ClearScriptObjectCache_511E20()
	})
	return f
}

func (f *classicScriptOwnershipFixture) run(t *testing.T, builtin asm.Builtin, args ...uint32) []uint32 {
	t.Helper()
	legacy.ClearScriptObjectCache_511E20()
	for _, unit := range f.objects {
		unit.ObjOwner, unit.OwnedFirst, unit.OwnedNext = nil, nil, nil
	}
	parentA, parentB, ancestor := f.objects["parent_a"], f.objects["parent_b"], f.objects["ancestor"]
	first, second, destroyed := f.objects["first"], f.objects["second"], f.objects["destroyed"]
	ancestor.OwnedFirst, parentA.OwnedFirst, parentB.OwnedFirst = parentA, first, second
	parentA.ObjOwner, parentB.ObjOwner, parentA.OwnedNext = ancestor, ancestor, parentB
	first.ObjOwner, second.ObjOwner, destroyed.ObjOwner, second.OwnedNext = parentA, parentB, parentB, destroyed

	returnWords := 0
	if builtin >= asm.BuiltinIsOwnedBy && builtin <= asm.BuiltinGroupIsOwnedByAny {
		returnWords = 1
	}
	vm := &f.engine.Server.NoxScriptVM
	program := classicBuiltinTestProgram("ObjectOwnershipProbe", "", builtin, returnWords, args...)
	if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
		t.Fatal(err)
	}
	// Read the builtin's raw result before the enclosing script restores its frame.
	callBuiltin := vm.CallBuiltinNative
	defer func() {
		vm.CallBuiltinNative = callBuiltin
		for vm.OperandStackDepth() != 0 {
			vm.PopU32()
		}
	}()
	var result []uint32
	vm.CallBuiltinNative = func(op asm.Builtin) error {
		if err := callBuiltin(op); err != nil {
			return err
		}
		switch depth := vm.OperandStackDepth(); depth {
		case 1:
		case 2:
			word := vm.PopU32()
			result = append(result, word)
			vm.PushU32(word)
		default:
			t.Fatalf("ownership builtin left %d operand words, want one or two", depth)
		}
		return nil
	}
	const sentinel uint32 = 0xaabbccdd
	vm.PushU32(sentinel)
	if err := vm.CallByIndex(0, parentA, destroyed); err != nil {
		t.Fatal(err)
	}
	if depth := vm.OperandStackDepth(); depth != returnWords+1 {
		t.Fatalf("restored frame has %d operand words, want %d", depth, returnWords+1)
	}
	if returnWords != 0 {
		vm.PopU32()
	}
	if vm.PopU32() != sentinel {
		t.Fatal("ownership builtin changed the previous operand")
	}
	return result
}

func TestClassicScriptOwnershipWritesRawGroupMembers(t *testing.T) {
	f := newClassicScriptOwnershipFixture(t)
	first, second := f.objects["first"], f.objects["second"]
	parentA, parentB, ancestor, matchingExtent := f.objects["parent_a"], f.objects["parent_b"], f.objects["ancestor"], f.objects["matching_extent"]
	f.run(t, asm.BuiltinGroupSetOwner, 63, 10)
	if first.ObjOwner != parentA || second.ObjOwner != parentB || matchingExtent.ObjOwner != ancestor || ancestor.OwnedFirst != matchingExtent {
		t.Error("nested record must resolve its direct extent words in place")
	}
	f.run(t, asm.BuiltinSetOwners, 1200, 21)
	if first.ObjOwner != parentA || parentA.OwnedFirst != first {
		t.Error("absent group changed ownership")
	}
	f.run(t, asm.BuiltinSetOwners, 13, 22)
	if second.ObjOwner != parentA || parentA.OwnedFirst != second || second.OwnedNext != first {
		t.Error("ownership assignment did not use the waypoint group's direct extent word")
	}
	f.run(t, asm.BuiltinGroupSetOwners, 9, 8)
	if first.ObjOwner != parentB || second.ObjOwner != parentB || parentB.OwnedFirst != first || first.OwnedNext != second {
		t.Error("duplicate raw members did not preserve owned-list insertion order")
	}
}

func TestClassicScriptOwnershipQueryOperandsAndResult_5145F0(t *testing.T) {
	f := newClassicScriptOwnershipFixture(t)
	for _, tc := range []struct {
		name    string
		builtin asm.Builtin
		args    [2]uint32
		result  []uint32
	}{
		{"chain-ancestor", asm.BuiltinIsOwnedBy, [2]uint32{21, 63}, []uint32{1}},
		{"group-is-in-subject-chain", asm.BuiltinGroupIsOwnedBy, [2]uint32{21, 15}, []uint32{1}},
		{"every-member-has-ancestor", asm.BuiltinIsOwnedByAny, [2]uint32{9, 63}, []uint32{1}},
		{"one-member-is-unowned", asm.BuiltinIsOwnedByAny, [2]uint32{18, 63}, []uint32{0}},
		{"every-pair-must-match", asm.BuiltinGroupIsOwnedByAny, [2]uint32{8, 9}, []uint32{0}},
		{"missing-raw-group", asm.BuiltinGroupIsOwnedBy, [2]uint32{21, 1200}, nil},
		{"missing-either-group", asm.BuiltinGroupIsOwnedByAny, [2]uint32{8, 1200}, nil},
		{"empty-existing-group", asm.BuiltinIsOwnedByAny, [2]uint32{12, 63}, []uint32{1}},
		{"high-group-index", asm.BuiltinGroupIsOwnedBy, [2]uint32{22, 0x80000100}, []uint32{1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := f.run(t, tc.builtin, tc.args[:]...); !slices.Equal(got, tc.result) {
				t.Errorf("builtin left result words %v, want %v", got, tc.result)
			}
		})
	}
}
