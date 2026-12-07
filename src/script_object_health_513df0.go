package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// restoreScriptObjectHealth_513DF0 reads the signed amount before resolving
// the target and calls 004EE460 only for a positive amount.
// GAME.EXE PE32 file offset 0x113DF0.
func restoreScriptObjectHealth_513DF0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	amount := script.PopI32()
	if target := script.PopObject(); target != nil && amount > 0 {
		script.s.UnitAdjustHP4EE460(target, amount, server.UnitAdjustHPRuntime4EE460{
			SetHP: legacy.Nox_xxx_unitSetHP_4E4560,
		})
	}
	return 0
}
