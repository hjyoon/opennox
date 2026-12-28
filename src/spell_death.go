package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE initializes the Death enchantment duration at 005C6164.
const deathEnchantDefaultFrames_5C6164 = 450

func castDeath_52C920(spellID spell.ID, _, owner, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_DEATH, lvl, args.Obj, spellBuffConf{
		Dur: deathEnchantDefaultFrames_5C6164, Once: true, Orig: owner, Offensive: true,
	})
}
