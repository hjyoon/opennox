package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castBlind_52C750(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_BLINDED, lvl, args.Obj, spellBuffConf{
		Dur: 4, DurInSec: true, Orig: owner, Offensive: true,
	})
}
