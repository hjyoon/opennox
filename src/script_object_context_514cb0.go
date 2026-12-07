package opennox

import "github.com/opennox/opennox/v1/server/noxscript"

// isScriptObjectTrigger_514CB0 compares the resolved object's script ID with
// the current trigger's raw ID. GAME.EXE PE32 file offset 0x113CB0.
func isScriptObjectTrigger_514CB0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var matches bool
	if unit := script.PopObject(); unit != nil {
		trigger := script.Trigger()
		matches = trigger != nil && unit.ScriptIDVal == trigger.ScriptIDVal
	}
	script.PushBool(matches)
	return 0
}

// isScriptObjectCaller_514CF0 compares the resolved object's script ID with
// the current caller's raw ID. GAME.EXE PE32 file offset 0x113CF0.
func isScriptObjectCaller_514CF0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var matches bool
	if unit := script.PopObject(); unit != nil {
		caller := script.Caller()
		matches = caller != nil && unit.ScriptIDVal == caller.ScriptIDVal
	}
	script.PushBool(matches)
	return 0
}

// readScriptTriggerHandle_514D30 reads the ID from the stored trigger pointer.
// GAME.EXE PE32 file offset 0x113D30.
func readScriptTriggerHandle_514D30(vm noxscript.VM) int {
	script := vm.(*noxScript)
	script.PushI32(int32(script.Trigger().ScriptID()))
	return 0
}

// readScriptCallerHandle_514D60 reads the ID from the stored caller pointer.
// GAME.EXE PE32 file offset 0x113D60.
func readScriptCallerHandle_514D60(vm noxscript.VM) int {
	script := vm.(*noxScript)
	script.PushI32(int32(script.Caller().ScriptID()))
	return 0
}

// clearScriptPlayerMessages_516BC0 resolves the handle before dispatching
// the player message clear. GAME.EXE PE32 file offset 0x116BC0.
func clearScriptPlayerMessages_516BC0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if playerUnit := script.PopObject(); playerUnit != nil {
		script.s.ClearPlayerScriptMessages_4D9760(playerUnit)
	}
	return 0
}
