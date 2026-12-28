package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castDetectMagic_52C8D0(spellID spell.ID, _, _, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_DETECTING, lvl, args.Obj, spellBuffConf{
		Dur: 60, DurInSec: true,
	})
}
