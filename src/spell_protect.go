package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func castProtectionFromElectricity_52D150(spellID spell.ID, _, _, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_PROTECT_FROM_ELECTRICITY, lvl, args.Obj, spellBuffConf{
		DurOpt: "ProtectElectricityEnchantDuration",
	})
}

func castProtectionFromPoison_52D1A0(spellID spell.ID, _, _, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_PROTECT_FROM_POISON, lvl, args.Obj, spellBuffConf{
		DurOpt: "ProtectPoisonEnchantDuration",
	})
}

func castProtectionFromFire_52D110(spellID spell.ID, _, _, _ *server.Object, args *server.SpellAcceptArg, lvl int) int {
	return castBuffSpell(spellID, server.ENCHANT_PROTECT_FROM_FIRE, lvl, args.Obj, spellBuffConf{
		DurOpt: "ProtectFireEnchantDuration",
	})
}
