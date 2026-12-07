package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
)

func TestReservedClassicObjectOperandsUseScriptHandleCache(t *testing.T) {
	world, units, _ := newClassicJournalScriptWorld(t)
	scriptID := units[0].ScriptIDVal
	for _, builtin := range []asm.Builtin{asm.BuiltinUnused1f, asm.BuiltinUnused20} {
		legacy.ClearScriptObjectCache_511E20()
		const precedingWord = 0x27182818
		if got := runClassicMapTargetBuiltin(t, world, "ReservedObjectLookup", "", builtin, 1, precedingWord, uint32(scriptID)); got != precedingWord {
			t.Fatalf("builtin %d returned operand %x, want %x", builtin, got, precedingWord)
		}
		if got := legacy.FindCachedScriptObject_511C50(int(scriptID)); got != units[0] {
			t.Fatalf("builtin %d cached %p, want %p", builtin, got, units[0])
		}
	}
}
