package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castLight_52C6D0(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, level int) int {
	return castBuffSpell(spellID, server.ENCHANT_LIGHT, level, args.Obj, spellBuffConf{
		DurOpt: "LightEnchantDuration", Orig: owner, Offensive: true,
	})
}
