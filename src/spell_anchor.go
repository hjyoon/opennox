package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castAnchor_52C390(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_ANCHORED, lvl, args.Obj, spellBuffConf{
		DurOpt: "AnchorEnchantDuration", Orig: owner, Offensive: true,
	})
}
