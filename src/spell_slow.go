package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castSlow(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_SLOWED, lvl, args.Obj, spellBuffConf{
		DurOpt: "SlowEnchantDuration", Orig: owner, Offensive: true,
	})
}
