package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE VA 0x53FEB0, PE32 file offset 0x13FEB0.
func activateBerserkerCharge_53FEB0(unit *server.Object) {
	if unit == nil {
		return
	}
	s := noxServer
	s.Spells.Dur.SpellDurationCancelSelected4FEE90(unit)
	if unit.HasEnchant(server.ENCHANT_CONFUSED) {
		unit.NextFacingDirection = server.RoundDir(int(unit.FacingDirection) + 4*s.Rand.Logic.IntClamp(-8, 8))
	}
	if unit.Class().Has(object.ClassPlayer) {
		if update := unit.UpdateDataPlayer(); update != nil {
			update.AnimationFrame = 0
		}
	}
	setPlayerState_4FA020(unit, server.PlayerStateAttack)
	asObjectS(unit).DisableEnchant(server.ENCHANT_INVISIBLE)
	asObjectS(unit).DisableEnchant(server.ENCHANT_INVULNERABLE)
	s.Spells.Dur.CancelFor(spell.SPELL_OVAL_SHIELD, unit)
	s.abilities.reportActiveAbilityState_4D8150(unit, server.AbilityBerserk, true)
}
