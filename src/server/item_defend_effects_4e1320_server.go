package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// ItemDefendEffectsRuntime4E1320 receives the original two-DWORD context,
// including its raw signed damage/type bits. Only context[0] is copied back.
type ItemDefendEffectsRuntime4E1320 struct {
	ApplyDefend func(*ModifierEff, *Object, *Object, *Object, *Object, *[2]int32)
}

// liveDamageDefendRuntime_4E1320 is shared by the world and inline player
// paths. Resolve each reached effect as inventory callbacks can replace it.
func liveDamageDefendRuntime_4E1320(
	canApply func(*ModifierEff) bool,
	apply func(*ModifierEff, *Object, *Object, *Object, *Object, int32, object.DamageType) int32,
	unsupported func(string, *Object, *Object, *Object, int32, object.DamageType),
) ItemDefendEffectsRuntime4E1320 {
	return ItemDefendEffectsRuntime4E1320{ApplyDefend: func(modifier *ModifierEff, item, owner, weapon, attacker *Object, context *[2]int32) {
		if canApply == nil || apply == nil || !canApply(modifier) {
			if unsupported != nil {
				unsupported("unsupported live late equipped-item defend effect", owner, attacker, weapon, context[0], object.DamageType(context[1]))
			}
			return
		}
		context[0] = apply(modifier, item, owner, weapon, attacker, context[0], object.DamageType(context[1]))
	}}
}

func ItemDefendEffects4E1320(target, source, weapon *Object, damage *int32, typ int32, r ItemDefendEffectsRuntime4E1320) int32 {
	return itemDefendEffects4E1320(target, source, weapon, typ, itemDefendEffectsHooks4E1320[*Object, *ModifierInitData, *ModifierEff]{
		lowDWORD:    func(obj *Object) int32 { return int32(uint32(uintptr(unsafe.Pointer(obj)))) },
		firstItem:   func(obj *Object) *Object { return obj.InvFirstItem },
		flags:       func(obj *Object) uint32 { return uint32(obj.ObjFlags) },
		initData:    func(obj *Object) *ModifierInitData { return obj.InitDataModifier() },
		modifier:    func(initData *ModifierInitData, slot int) *ModifierEff { return initData.Modifiers[slot] },
		hasDefend:   func(effect *ModifierEff) bool { return effect.Defend.Callback != nil },
		loadDamage:  func() int32 { return *damage },
		storeDamage: func(value int32) { *damage = value },
		applyDefend: r.ApplyDefend,
		nextItem:    func(obj *Object) *Object { return obj.InvNextItem },
	})
}
