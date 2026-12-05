package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_warriorBerserker_53FEB0(u *server.Object) {
	if u == nil {
		return
	}
	s := noxServer
	s.Spells.Dur.SpellDurationCancelSelected4FEE90(u)
	if u.HasEnchant(server.ENCHANT_CONFUSED) {
		u.NextFacingDirection = server.RoundDir(int(u.FacingDirection) + 4*s.Rand.Logic.IntClamp(-8, 8))
	}
	if u.Class().Has(object.ClassPlayer) {
		if ud := u.UpdateDataPlayer(); ud != nil {
			ud.AnimationFrame = 0
		}
	}
	nox_xxx_playerSetState_4FA020(u, server.PlayerStateAttack)
	asObjectS(u).DisableEnchant(server.ENCHANT_INVISIBLE)
	asObjectS(u).DisableEnchant(server.ENCHANT_INVULNERABLE)
	s.Spells.Dur.CancelFor(spell.SPELL_OVAL_SHIELD, u)
	s.abilities.reportActiveState_4D8150(u, server.AbilityBerserk, true)
}
