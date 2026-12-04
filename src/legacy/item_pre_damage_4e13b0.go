package legacy

import (
	"log/slog"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type itemPreDamageFunctions4E13B0 struct {
	drainMana unsafe.Pointer
	vampirism unsafe.Pointer
	poison    unsafe.Pointer
	panic     unsafe.Pointer
	sympathy  unsafe.Pointer
}

func itemPreDamageFunctionsNative4E13B0() itemPreDamageFunctions4E13B0 {
	return itemPreDamageFunctions4E13B0{
		drainMana: itemPreDamageIDs[0],
		vampirism: itemPreDamageIDs[1],
		poison:    itemPreDamageIDs[2],
		panic:     itemPreDamageIDs[3],
		sympathy:  itemPreDamageIDs[4],
	}
}

func itemPreDamageCanApplyNative4E13B0(effect *server.ModifierEff) bool {
	if effect == nil || effect.AttackPreDamage.Callback == nil {
		return true
	}
	fnc := effect.AttackPreDamage.Callback
	fns := itemPreDamageFunctionsNative4E13B0()
	return fnc == fns.drainMana || fnc == fns.vampirism || fnc == fns.poison ||
		fnc == fns.panic || fnc == fns.sympathy || supportsLegacyDamageCallbacks()
}

// itemPreDamageApplyNative4E13B0 preserves the callback contract of GAME.EXE
// 004E13B0 without narrowing object or damage pointers to the original ABI32
// integer parameters. Unknown callbacks retain the PE32 fallback only.
func itemPreDamageApplyNative4E13B0(
	effect *server.ModifierEff,
	weapon, source, target *server.Object,
	damage *int32,
) {
	if effect == nil || effect.AttackPreDamage.Callback == nil || !itemPreDamageCanApplyNative4E13B0(effect) {
		return
	}
	server.CallModifierAttackEffect(effect.AttackPreDamage.Callback, effect, weapon, source, target, unsafe.Pointer(damage))
}

func Nox_xxx_itemApplyPreDamageEffect_4E13B0(target, source, weapon *server.Object, damage *int32) int32 {
	return server.ItemPreDamage4E13B0(target, source, weapon, damage, server.ItemPreDamageRuntime4E13B0{
		ApplyPreDamage: func(effect *server.ModifierEff, weapon, source, target *server.Object, damage *int32) {
			if !itemPreDamageCanApplyNative4E13B0(effect) {
				// Never jump to an unported PE32 callback with LP64
				// records. Report it at use and continue the live slots.
				s := GetServer().S()
				if s.Log != nil {
					fields := []any{slog.String("procedure", "004E13B0"), slog.Bool("damage_present", damage != nil)}
					if damage != nil {
						fields = append(fields, slog.Int64("damage", int64(*damage)))
					}
					s.Log.Error("weapon pre-damage native callback is not ported", fields...)
				}
				return
			}
			// The helper passes even a nil damage address. Poison does
			// not use this argument; each stock callback owns its reads.
			itemPreDamageApplyNative4E13B0(effect, weapon, source, target, damage)
		},
	})
}

func init() {
	server.RegisterNativeModifAttackEffect("DrainManaEffect", itemPreDamageIDs[0], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, _ *server.Object, owner, target *server.Object, context unsafe.Pointer) {
			modifierDrainMana4E0740(effect, owner, target, (*int32)(context), modifierResourceServices)
		})
	server.RegisterNativeModifAttackEffect("VampirismEffect", itemPreDamageIDs[1], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, _ *server.Object, owner, target *server.Object, context unsafe.Pointer) {
			modifierVampirism4E07C0(effect, owner, target, (*int32)(context), modifierResourceServices)
		})
	server.RegisterNativeModifAttackEffect("PoisonEffect", itemPreDamageIDs[2], server.ModEffectParseInt,
		func(effect *server.ModifierEff, _ *server.Object, owner, target *server.Object, _ unsafe.Pointer) {
			applyModifierPoison4E0850(effect, owner, target, modifierPoisonFacing4E0850, Nox_xxx_activatePoison_4EE7E0, reportModifierStatus4E04D0)
		})
	server.RegisterNativeModifDamageEffect("PanicEffect", itemPreDamageIDs[3], server.ModEffectParseInt,
		func(*server.ModifierEff, unsafe.Pointer) {})
	server.RegisterNativeModifAttackEffect("SympathyEffect", itemPreDamageIDs[4], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, _ *server.Object, owner, target *server.Object, context unsafe.Pointer) {
			modifierSympathy4E08E0(effect, owner, target, (*int32)(context), modifierResourceServices)
		})
}
