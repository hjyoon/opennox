package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// Unused1f runs the original handle resolution and its cache accesses.
// GAME.EXE 005129C0, PE32 file offset 0x1129C0.
func (s noxScriptNS) Unused1f(scriptObjectID int) {
	s.s.noxScript.ScriptToObject(scriptObjectID)
}

// Unused20 runs the same handle lookup at GAME.EXE 005129E0.
// PE32 file offset 0x1129E0.
func (s noxScriptNS) Unused20(scriptObjectID int) {
	s.s.noxScript.ScriptToObject(scriptObjectID)
}

// Unused5e stores the selected wide string and returns its table index.
// GAME.EXE 00513F70, PE32 file offset 0x113F70.
func (s noxScriptNS) Unused5e(stringLabel string) int {
	variant := lookupClassicScriptText_40F1D0(s.s, stringLabel)
	return legacy.StoreLegacyScriptString_512E80(variant.Str)
}

func (noxScriptNS) Unused74(int, int) {}

// GAME.EXE PE32 file offset 0x116790. The classic bytecode return is a raw
// DWORD. A missing object returns the dispatch word saved at 00516790.
func readScriptMigrateSubclassFlag_516790(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if unit := script.PopObject(); unit != nil {
		script.PushBool(server.ScriptObjectHasSubclassBit8_516790(unit))
	} else {
		script.PushU32(script.builtinOffsetTableScanWord_508C92())
	}
	return 0
}

// GAME.EXE PE32 file offset 0x116850. The unresolved branch at 0051687A
// pushes the same original dispatch word as the migration predicate.
func readScriptMonitorSubclassFlag_516850(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if unit := script.PopObject(); unit != nil {
		script.PushBool(server.ScriptObjectHasSubclassBit7_516850(unit))
	} else {
		script.PushU32(script.builtinOffsetTableScanWord_508C92())
	}
	return 0
}

func (s noxScriptNS) Unknownb8(objectID int) bool {
	return server.ScriptObjectHasSubclassBit8_516790(s.s.noxScript.ScriptToObject(objectID))
}

func (s noxScriptNS) Unknownb9(objectID int) bool {
	return server.ScriptObjectHasSubclassBit7_516850(s.s.noxScript.ScriptToObject(objectID))
}

func (s noxScriptNS) Unknownc4() {
	noxClient.Nox_video_stopAllFades44E040()
}
