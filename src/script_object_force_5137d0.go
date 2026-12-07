package opennox

import "github.com/opennox/opennox/v1/server/noxscript"

// addScriptObjectForce_5137D0 resolves the object after popping both force
// components. GAME.EXE PE32 file offset 0x1137D0.
func addScriptObjectForce_5137D0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	force := script.PopPointf()
	if target := script.PopObject(); target != nil {
		target.AddScriptForce_5137F7(force)
	}
	return 0
}

// pushScriptObjectAwayFromPoint_513820 pops the X/Y origin and magnitude and
// applies the signed map offsets to the deltas. GAME.EXE PE32 offset 0x113820.
func pushScriptObjectAwayFromPoint_513820(vm noxscript.VM) int {
	script := vm.(*noxScript)
	origin := script.PopPointf()
	magnitude := script.PopF32()
	if target := script.PopObject(); target != nil {
		target.PushFromScriptPoint_513850(origin, magnitude, script.DPos())
	}
	return 0
}
