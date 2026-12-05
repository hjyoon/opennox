package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var readinessEffectID, recoilEffectID, projectileSpeedEffectID unsafe.Pointer

func ReadinessEffectPointer4E0960() unsafe.Pointer       { return readinessEffectID }
func RecoilEffectPointer4E0640() unsafe.Pointer          { return recoilEffectID }
func ProjectileSpeedEffectPointer4E09B0() unsafe.Pointer { return projectileSpeedEffectID }

func registerProjectileModifiers(readiness, recoil, speed unsafe.Pointer) {
	readinessEffectID, recoilEffectID, projectileSpeedEffectID = readiness, recoil, speed
	server.RegisterNativeModifDamageEffect("ReadinessEffect", readiness, server.ModEffectParseInt, func(*server.ModifierEff, unsafe.Pointer) {})
	server.RegisterNativeModifAttackEffect("RecoilEffect", recoil, server.ModEffectParseFloat, applyModifierRecoil4E0640)
	server.RegisterNativeModifDamageEffect("ProjectileSpeedEffect", speed, server.ModEffectParseFloat,
		func(effect *server.ModifierEff, context unsafe.Pointer) {
			applyModifierProjectileSpeed4E09B0(effect, (*server.Object)(context))
		})
}

func applyModifierRecoil4E0640(effect *server.ModifierEff, weapon, _, target *server.Object, _ unsafe.Pointer) {
	if effect != nil && weapon != nil && target != nil {
		applyForceExport52DF80(target, unsafe.Pointer(&weapon.WorldPosition), effect.AttackPreHit.FloatArg)
	}
}

// Nox_xxx_itemCheckReadinessEffect_4E0960 restores the modifier lookup without
// sending the native item or ModifierEff pointers through the ABI32 C body.
// Readiness effects occupy the two enchantment modifier slots.
func Nox_xxx_itemCheckReadinessEffect_4E0960(item *server.Object) int32 {
	const readinessClasses = uint32(0x13001000)
	if item == nil || uint32(item.ObjClass)&readinessClasses == 0 || item.InitData == nil {
		return 0
	}
	for _, mod := range item.InitDataModifier().Modifiers[2:] {
		if mod != nil && mod.Attack.Callback == ReadinessEffectPointer4E0960() {
			return mod.Attack.IntArg
		}
	}
	return 0
}

func applyModifierProjectileSpeed4E09B0(effect *server.ModifierEff, projectile *server.Object) {
	if effect != nil && projectile != nil {
		projectile.MovementSpeed = server.ModifierScalarMultiply32(projectile.MovementSpeed, effect.Attack.FloatArg)
	}
}
