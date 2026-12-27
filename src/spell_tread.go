package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE VA 0x5400B0, PE32 file offset 0x1400B0.
func activateTreadLightly_5400B0(unit *server.Object, duration int) {
	if unit == nil {
		return
	}
	if !unit.Class().Has(object.ClassPlayer) {
		return
	}
	s := noxServer
	if update := unit.UpdateDataPlayer(); update != nil {
		if update.State == server.PlayerStateRun {
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
		}
		asObjectS(unit).ApplyEnchant(server.ENCHANT_SNEAK, duration, int(update.Player.SpellLvl[server.AbilityTreadLightly]))
		s.abilities.reportActiveAbilityState_4D8150(unit, server.AbilityTreadLightly, true)
		legacy.Nox_xxx_frameCounterSetCopyToNextFrame_5281D0()
	}
}
