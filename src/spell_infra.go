package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castInfravision_52CA30(spellID spell.ID, _, _, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_INFRAVISION, lvl, args.Obj, spellBuffConf{
		DurOpt: "InfravisionEnchantDuration",
	})
}

// GAME.EXE VA 0x540110, PE32 file offset 0x140110.
func activateInfravision_540110(unit *server.Object, duration int) {
	if unit == nil {
		return
	}
	if !unit.Class().Has(object.ClassPlayer) {
		return
	}
	s := noxServer
	if update := unit.UpdateDataPlayer(); update != nil {
		asObjectS(unit).ApplyEnchant(server.ENCHANT_INFRAVISION, duration, int(update.Player.SpellLvl[server.AbilityInfravis]))
		s.abilities.reportActiveAbilityState_4D8150(unit, server.AbilityInfravis, true)
	}
}
