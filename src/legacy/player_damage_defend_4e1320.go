package legacy

import (
	"log/slog"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

type playerDamageLateDefendFunctions4E1320 struct {
	armorMultiplier      unsafe.Pointer
	durabilityMultiplier unsafe.Pointer
	resilience           unsafe.Pointer
	inversion            unsafe.Pointer
	grip                 unsafe.Pointer
	breaking             unsafe.Pointer
	punctureProne        unsafe.Pointer
}

func playerDamageLateDefendFunctionsNative4E1320() playerDamageLateDefendFunctions4E1320 {
	return playerDamageLateDefendFunctions4E1320{
		armorMultiplier:      modifierDefendScalarIDs[0],
		durabilityMultiplier: modifierDefendScalarIDs[1],
		resilience:           modifierDefendScalarIDs[2],
		inversion:            modifierPredicatesCallback4E03D0(0),
		grip:                 modifierPredicatesCallback4E03D0(1),
		breaking:             modifierDefendScalarIDs[3],
		punctureProne:        modifierDefendScalarIDs[4],
	}
}

func playerDamageCanApplyLateDefendNative4E1320(effect *server.ModifierEff) bool {
	if effect == nil || effect.Defend.Callback == nil {
		return true
	}
	fnc := effect.Defend.Callback
	fns := playerDamageLateDefendFunctionsNative4E1320()
	return fnc == fns.armorMultiplier || fnc == fns.durabilityMultiplier ||
		fnc == fns.resilience || fnc == fns.inversion || fnc == fns.grip ||
		fnc == fns.breaking || fnc == fns.punctureProne ||
		supportsLegacyDamageCallbacks()
}

// playerDamageApplyLateDefendNative4E1320 preserves the unusual callback
// contract of GAME.EXE 004E1320. The two multiplier effects reinterpret the
// first int32 context word as binary32, while Inversion and Grip overwrite it
// with a boolean derived from the defend-collide value at the original +96.
func playerDamageApplyLateDefendNative4E1320(
	effect *server.ModifierEff,
	item, target, weapon, source *server.Object,
	damage int32,
	typ object.DamageType,
) int32 {
	if effect == nil || effect.Defend.Callback == nil {
		return damage
	}
	fnc := effect.Defend.Callback
	fns := playerDamageLateDefendFunctionsNative4E1320()
	switch fnc {
	case fns.armorMultiplier:
		value := server.ModifierArmorMultiplier4E0370(math.Float32frombits(uint32(damage)), effect.Defend.FloatArg)
		return int32(math.Float32bits(value))
	case fns.durabilityMultiplier:
		value := server.ModifierDurabilityMultiplier4E0380(math.Float32frombits(uint32(damage)), effect.Defend.FloatArg)
		return int32(math.Float32bits(value))
	case fns.resilience, fns.breaking, fns.punctureProne:
		return damage
	case fns.inversion:
		return int32(bool2int(effect.DefendCollide.IntArg >= 1))
	case fns.grip:
		return int32(bool2int(effect.DefendCollide.IntArg < 1))
	}
	if !supportsLegacyDamageCallbacks() {
		return damage
	}
	context := [2]int32{damage, int32(typ)}
	callForeignLateDefend4E1320(fnc, effect, item, target, weapon, source, &context)
	return context[0]
}

func Nox_xxx_itemApplyDefendEffect2_4E1320(target, source, weapon *server.Object, damage *int32, typ object.DamageType) int32 {
	return server.ItemDefendEffects4E1320(target, source, weapon, damage, int32(typ), server.ItemDefendEffectsRuntime4E1320{
		ApplyDefend: func(effect *server.ModifierEff, item, target, weapon, source *server.Object, context *[2]int32) {
			if !playerDamageCanApplyLateDefendNative4E1320(effect) {
				// An arbitrary PE32 callback cannot receive these LP64
				// records. Keep it visible without a C fallback.
				s := GetServer().S()
				if s.Log != nil {
					s.Log.Error("equipped Defend native callback is not ported",
						slog.String("procedure", "004E1320"), slog.Int64("damage", int64(context[0])), slog.Int64("damage_type", int64(context[1])))
				}
				return
			}
			context[0] = playerDamageApplyLateDefendNative4E1320(effect, item, target, weapon, source, context[0], object.DamageType(context[1]))
		},
	})
}
