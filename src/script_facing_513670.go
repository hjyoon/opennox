package opennox

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// readScriptObjectDirection_513670 sign-extends the current facing WORD at
// object offset 0x7C. GAME.EXE PE32 file offset 0x113670.
func readScriptObjectDirection_513670(vm noxscript.VM) int {
	script := vm.(*noxScript)
	actor := script.PopObject()
	script.PushI32(int32(int16(actor.Dir1())))
	return 0
}

// setScriptObjectAngle_513780 wraps the signed angle to one revolution
// before storing both facing words. GAME.EXE PE32 file offset 0x113780.
func setScriptObjectAngle_513780(vm noxscript.VM) int {
	script := vm.(*noxScript)
	angle := script.PopI32()
	if actor := script.PopObject(); actor != nil {
		direction := server.RoundDir(int(angle))
		actor.NextFacingDirection = direction // GAME.EXE 005137C3.
		actor.FacingDirection = direction     // GAME.EXE 005137C7.
	}
	return 0
}

// turnScriptObjectTowardTarget_514050 resolves the actor first, then uses
// the retained x87 deltas and binary32 spills at 0051407A through 0051408F.
// GAME.EXE PE32 file offset 0x114050.
func turnScriptObjectTowardTarget_514050(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	actor := script.PopObject()
	target := script.ScriptToObject(targetHandle)
	if actor != nil && target != nil {
		direction := server.ScriptSpellAimDirection_514F67(actor.Pos(), target.Pos())
		actor.NextFacingDirection = direction // GAME.EXE 0051409B.
		actor.FacingDirection = direction     // GAME.EXE 0051409F.
	}
	return 0
}
