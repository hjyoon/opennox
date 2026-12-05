package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

type stockModifierAddresses struct {
	stun, confuse, fireRing, blueFireRing  unsafe.Pointer
	frost, parasite, attraction, replenish unsafe.Pointer
}

func registerStockModifierEffects(ids stockModifierAddresses) {
	server.RegisterNativeModifAttackEffect("StunEffect", ids.stun, server.ModEffectParseInt,
		func(effect *server.ModifierEff, _, owner, target *server.Object, _ unsafe.Pointer) {
			applyModifierStatusCast4E04D0(effect, owner, target, 0, castStunCall52C2C0, reportModifierStatus4E04D0)
		})
	server.RegisterNativeModifAttackEffect("ConfuseEffect", ids.confuse, server.ModEffectParseInt,
		func(effect *server.ModifierEff, _, owner, target *server.Object, _ unsafe.Pointer) {
			applyModifierStatusCast4E04D0(effect, owner, target, 1, castConfuseCall52C1E0, reportModifierStatus4E04D0)
		})
	server.RegisterNativeModifAttackEffect("FireRingEffect", ids.fireRing, server.ModEffectParseInt,
		func(effect *server.ModifierEff, item, owner, target *server.Object, _ unsafe.Pointer) {
			ApplyFireRingModifier_4E05B0(effect.C(), item, owner, target)
		})
	server.RegisterNativeModifAttackEffect("BlueFireRingEffect", ids.blueFireRing, server.ModEffectParseInt,
		func(effect *server.ModifierEff, item, owner, target *server.Object, _ unsafe.Pointer) {
			ApplyBlueFireRingModifier_4E05F0(effect.C(), item, owner, target)
		})
	server.RegisterNativeModifDamageEffect("FrostEffect", ids.frost, server.ModEffectParseInt, func(*server.ModifierEff, unsafe.Pointer) {})
	noopUpdate := func(*server.ModifierEff, *server.Object) {}
	server.RegisterNativeModifUpdateEffect("ParasiteUpdate", ids.parasite, server.ModEffectParseInt, noopUpdate)
	server.RegisterNativeModifUpdateEffect("AttractionUpdate", ids.attraction, server.ModEffectParseInt, noopUpdate)
	server.RegisterNativeModifUpdateEffect("ContinualReplenishmentUpdate", ids.replenish, server.ModEffectParseInt, continualReplenishmentEffectCall4E02C0)
}

func applyModifierStatusCast4E04D0(
	effect *server.ModifierEff,
	owner, target *server.Object,
	status int32,
	cast func(*server.Object, *server.SpellAcceptArg, int32) int32,
	inform func(byte, int32),
) {
	if !target.ObjClass.HasAny(modifierUnitClasses) {
		return
	}
	arg := server.SpellAcceptArg{Obj: target, Pos: target.WorldPosition}
	var power int32
	if effect != nil {
		power = effect.AttackPreHit.IntArg
	}
	cast(owner, &arg, power)
	if target.ObjClass.Has(object.ClassPlayer) {
		update := (*server.PlayerUpdateData)(target.UpdateData)
		inform(update.Player.PlayerInd, status)
	}
}

func continualReplenishmentEffectCall4E02C0(effect *server.ModifierEff, item *server.Object) {
	server.EffectContinualReplenishment4E02C0(
		effect, item,
		func() uint32 { return GetServer().S().Frame() },
		Nox_xxx_netReportCharges_4D82B0,
	)
}
