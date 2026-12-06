package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// keepScriptMonsterDown_516C70 sets the stay-dead flag through 00516C90.
// GAME.EXE PE32 file offset 0x116C70.
func keepScriptMonsterDown_516C70(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if unit := script.PopObject(); unit != nil {
		unit.ZombieStayDown()
	}
	return 0
}

// keepScriptMonsterGroupDown_516CB0 uses the original group walker and the
// stay-dead callback at 00516C90. GAME.EXE PE32 file offset 0x116CB0.
func keepScriptMonsterGroupDown_516CB0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupObjects_502670(script.PopGroup(), (*server.Object).ZombieStayDown)
}

// raiseScriptZombie_516CE0 resolves the actor and dispatches 00516D00.
// GAME.EXE PE32 file offset 0x116CE0.
func raiseScriptZombie_516CE0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if unit := script.PopObject(); unit != nil {
		legacy.MonsterScriptRaiseZombie_516D00(unit)
	}
	return 0
}

// raiseScriptZombieGroup_516D40 dispatches 00516D00 for every object leaf of
// the raw group. GAME.EXE PE32 file offset 0x116D40.
func raiseScriptZombieGroup_516D40(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupObjects_502670(script.PopGroup(), legacy.MonsterScriptRaiseZombie_516D00)
}
