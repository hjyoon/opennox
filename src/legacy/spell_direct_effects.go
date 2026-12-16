package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const shieldUnavailableFlags52F5A0 = object.FlagDead | object.FlagDestroyed

type shieldNativeDeps52F5A0 struct {
	balance func(string, int) float64
	frame   func() uint32
	apply   func(*server.Object, int, int16, byte)
	off     func(*server.Object, int) int
}

// GAME.EXE 0052F5FE and 0052F635 store the balance value as binary32 before
// using the gameplay FISTP conversion.
func shieldBalanceValue52F5A0(value float64) int32 {
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(value))
}

func shieldCreateNative52F5A0(sp *server.DurSpell, deps shieldNativeDeps52F5A0) int {
	target := sp.Target
	if target == nil || target.Flags().HasAny(shieldUnavailableFlags52F5A0) ||
		target.Class().Has(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterLarge) ||
		!target.Class().HasAny(object.MaskUnits) {
		return 1
	}
	duration := shieldBalanceValue52F5A0(deps.balance("ShieldDuration", int(int32(sp.Level-1))))
	power := byte(sp.Level)
	deps.apply(sp.Target, int(server.ENCHANT_SHIELD), int16(duration), power)
	frame := deps.frame()
	healthIndex := int(int32(sp.Level - 1))
	sp.ExpirationFrame = frame + uint32(duration)
	sp.EffectData0 = shieldBalanceValue52F5A0(deps.balance("ShieldHealth", healthIndex))
	return 0
}

func shieldUpdateNative52F650(sp *server.DurSpell) int {
	if sp.Target == nil || sp.Target.Flags().HasAny(shieldUnavailableFlags52F5A0) {
		return 1
	}
	return 0
}

func shieldDestroyNative52F670(sp *server.DurSpell, deps shieldNativeDeps52F5A0) int {
	if sp.Target == nil {
		return 0
	}
	return deps.off(sp.Target, int(server.ENCHANT_SHIELD))
}

func shieldNativeDeps() shieldNativeDeps52F5A0 {
	return shieldNativeDeps52F5A0{
		balance: func(key string, index int) float64 {
			return GetServer().S().Balance.FloatInd(key, index)
		},
		frame: func() uint32 {
			return GetServer().S().Frame()
		},
		apply: func(obj *server.Object, buff int, duration int16, power byte) {
			Nox_xxx_buffApplyTo_4FF380(obj, server.EnchantID(buff), int(duration), int(power))
		},
		off: func(obj *server.Object, buff int) int {
			return int(spellBuffOffLegacy4FF5B0(obj, int32(buff)))
		},
	}
}

// The duration dispatcher can invoke these callbacks directly while keeping
// their original C addresses as spell-definition identities.
func SpellShieldCreateNative52F5A0(sp *server.DurSpell) int32 {
	return int32(shieldCreateNative52F5A0(sp, shieldNativeDeps()))
}

func SpellShieldUpdateNative52F650(sp *server.DurSpell) int32 {
	return int32(shieldUpdateNative52F650(sp))
}

func SpellShieldDestroyNative52F670(sp *server.DurSpell) int32 {
	return int32(shieldDestroyNative52F670(sp, shieldNativeDeps()))
}

func Nox_xxx_castConfuse_52C1E0(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(castConfuseCall52C1E0(owner, arg, int32(level)))
}
func Nox_xxx_castStun_52C2C0(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(castStunCall52C2C0(owner, arg, int32(level)))
}
func Nox_xxx_useShock_52C5A0(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(castShockCall52C5A0(owner, castingObject, arg, int32(level)))
}

var castConfuseCall52C1E0 = func(caster *server.Object, arg *server.SpellAcceptArg, power int32) int32 {
	return GetServer().S().CastConfuse52C1E0(caster, arg, power, server.CastConfuseRuntime52C1E0{
		BuffApply:   buffApplyCall4FF380,
		Attribution: recordPlayerAttributionRuntime4E7540,
	})
}

var castStunCall52C2C0 = func(caster *server.Object, arg *server.SpellAcceptArg, power int32) int32 {
	return GetServer().S().CastStun52C2C0(caster, arg, power, server.CastStunRuntime52C2C0{
		BuffApply:   buffApplyCall4FF380,
		Attribution: recordPlayerAttributionRuntime4E7540,
	})
}

var castShockCall52C5A0 = func(caster, context *server.Object, arg *server.SpellAcceptArg, power int32) int32 {
	return server.CastShock52C5A0(caster, context, arg, power, server.CastShockRuntime52C5A0{
		GlyphTypeCache: GlyphSpellTypeCache_833B34(),
		LookupTypeID: func(name string) uint32 {
			return uint32(GetServer().S().Types.IndByID(name))
		},
		BalanceFloat: func(key string) float64 {
			return GetServer().S().Balance.Float(key)
		},
		BalanceFloatInd: func(key string, index int32) float64 {
			return GetServer().S().Balance.FloatInd(key, int(index))
		},
		BuffApply: buffApplyCall4FF380,
	})
}
