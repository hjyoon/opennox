package opennox

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// randomScriptFloat_512D70 pops binary32 bounds and pushes the result of the
// original x87 store. GAME.EXE PE32 file offset 0x112D70.
func randomScriptFloat_512D70(vm noxscript.VM) int {
	script := vm.(*noxScript)
	maximum := script.PopU32()
	minimum := script.PopU32()
	script.PushU32(script.s.ScriptRandomFloatWord_512D8F(minimum, maximum))
	return 0
}

// randomScriptInt_512DB0 passes both bounds as signed DWORDs.
// GAME.EXE PE32 file offset 0x112DB0.
func randomScriptInt_512DB0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	maximum := script.PopI32()
	minimum := script.PopI32()
	script.PushI32(script.s.RandomInt415FA0(minimum, maximum))
	return 0
}

// distanceBetweenScriptPoints_513E20 consumes two X/Y pairs and returns one
// binary32 result. GAME.EXE PE32 file offset 0x113E20.
func distanceBetweenScriptPoints_513E20(vm noxscript.VM) int {
	script := vm.(*noxScript)
	target := script.PopPointf()
	origin := script.PopPointf()
	script.PushF32(server.ScriptPointDistance_513E47(origin, target))
	return 0
}
