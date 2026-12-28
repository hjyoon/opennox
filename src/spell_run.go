package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castRun_52C680(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_RUN, lvl, args.Obj, spellBuffConf{
		DurOpt: "RunEnchantDuration", Orig: owner, Offensive: true,
	})
}
