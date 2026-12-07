package opennox

import "github.com/opennox/opennox/v1/server/noxscript"

// readScriptObjectGold_516120 reads the gold DWORD after resolving the object.
// GAME.EXE PE32 file offset 0x116120. OpenNox also exposes gold pile amounts.
func readScriptObjectGold_516120(vm noxscript.VM) int {
	script := vm.(*noxScript)
	unit := asObjectS(script.PopObject())
	script.PushU32(uint32(unit.GetGold()))
	return 0
}

// changeScriptObjectGold_516160 takes a signed DWORD delta. The player
// adjustment is at 004FA620. GAME.EXE PE32 file offset 0x116160.
func changeScriptObjectGold_516160(vm noxscript.VM) int {
	script := vm.(*noxScript)
	goldDelta := int(script.PopI32())
	unit := asObjectS(script.PopObject())
	unit.ChangeGold(goldDelta)
	return 0
}
