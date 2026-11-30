//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var inventoryIdentifyAttackTokens [3]byte

var inventoryIdentifyAttackIDs = [3]unsafe.Pointer{
	unsafe.Pointer(&inventoryIdentifyAttackTokens[0]),
	unsafe.Pointer(&inventoryIdentifyAttackTokens[1]),
	unsafe.Pointer(&inventoryIdentifyAttackTokens[2]),
}

func init() {
	server.RegisterNativeModifAttackEffect("LightningEffect", inventoryIdentifyAttackIDs[0], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, item, owner, target *server.Object, _ unsafe.Pointer) {
			modifierLightning4E06F0(effect, item, owner, target, modifierResourceServices)
		})
	server.RegisterNativeModifAttackEffect("FireEffect", inventoryIdentifyAttackIDs[1], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, item, owner, target *server.Object, _ unsafe.Pointer) {
			GetServer().S().Nox_xxx_fireEffect_4E0550(effect.C(), item, owner, target)
		})
	server.RegisterNativeModifDamageEffect("DamageMultiplierEffect", inventoryIdentifyAttackIDs[2], server.ModEffectParseFloat,
		func(effect *server.ModifierEff, context unsafe.Pointer) {
			applyModifierDamageMultiplier4E04C0(effect, (*float32)(context))
		})
}
