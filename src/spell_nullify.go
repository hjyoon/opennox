package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castNullify_52C230(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_ANTI_MAGIC, lvl, args.Obj, spellBuffConf{
		Dur: noxServer.abilities.defs[server.AbilityWarcry].activeDuration, Orig: owner, Offensive: true,
	})
}
