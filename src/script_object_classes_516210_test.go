package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptClassPreservesMissingNameBranch(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	world.Objs.List = &server.Object{ScriptIDVal: 21, ObjClass: object.ClassMonster}
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	for _, tc := range []struct {
		name   string
		handle uint32
		want   uint32
	}{
		{"MONSTER", 21, 1},
		{"PLAYER", 21, 0},
		{"CLASS_MONSTER", 21, 1},
		{"ENEMY", 21, 1},
		{"CLASS_MONSTER", 999, 0},
	} {
		program := classicBuiltinTestProgram("ClassCondition", tc.name, asm.BuiltinHasClass, 1, tc.handle, 0)
		vm := &world.Server.NoxScriptVM
		if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
			t.Fatal(err)
		}
		fn := &vm.Funcs()[0]
		code := fn.Code[:len(fn.Code)-1]
		falseTarget := uint32(len(code) + 5)
		fn.Code = append(code,
			uint32(asm.OpJumpIfNot), falseTarget,
			uint32(asm.OpPushInt), 1, uint32(asm.OpReturn),
			uint32(asm.OpPushInt), 0, uint32(asm.OpReturn),
		)
		if err := vm.CallByIndex(0, nil, nil); err != nil {
			t.Fatal(err)
		}
		if depth := vm.OperandStackDepth(); depth != 1 {
			t.Fatalf("class condition for %q left %d stack words, want 1", tc.name, depth)
		}
		if got := vm.PopU32(); got != tc.want {
			t.Fatalf("class condition for %q on handle %d = %d, want %d", tc.name, tc.handle, got, tc.want)
		}
	}
}

func TestClassicScriptSubclassUsesNamedRows(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	world.Objs.List = &server.Object{ScriptIDVal: 21, ObjClass: object.ClassArmor, ObjSubClass: 0x08}
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	for _, tc := range []struct {
		name string
		want uint32
	}{{"SHOPKEEPER", 1}, {"SHOPKEEPER\x00suffix", 1}, {"shopkeeper", 0}, {"NPC", 0}, {"", 0}} {
		if got := runClassicMapTargetBuiltin(t, world, "SubclassCheck", tc.name, asm.BuiltinHasSubclass, 1, 21, 0); got != tc.want {
			t.Fatalf("HasSubclass(%q) = %d, want %d", tc.name, got, tc.want)
		}
	}
}
