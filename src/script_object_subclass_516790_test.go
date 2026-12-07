package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptSubclassPredicatesPreserveMissingHandleWord(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	const handle = 0x210f
	unit := server.Object{ScriptIDVal: handle, ObjClass: object.ClassWeapon}
	world.Objs.List = &unit
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		world.Objs.List = nil
	})
	for _, opcode := range []asm.Builtin{asm.BuiltinUnknownb8, asm.BuiltinUnknownb9} {
		for _, tc := range []struct {
			name string
			id   uint32
			bits object.SubClass
			want uint32
		}{
			{name: "Bare", id: handle + 1},
			{name: "Qualified%9%23%-47", id: handle + 1, want: 0x005C3408},
			{name: "Qualified%9%23%-47", id: handle},
			{name: "Qualified%9%23%-47", id: handle, bits: 0x180, want: 1},
		} {
			unit.ObjSubClass = tc.bits
			if got := runClassicMapTargetBuiltin(t, world, tc.name, "", opcode, 1, tc.id); got != tc.want {
				t.Errorf("%s opcode %d (handle %#x, subclass %#x) = %#x, want %#x", tc.name, opcode, tc.id, tc.bits, got, tc.want)
			}
		}
	}
}
