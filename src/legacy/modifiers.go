package legacy

/*
#include "defs.h"
#include "cgo_const.h"
#include "common__object__modifier.h"
#include "regeneration_raw_4e01d0.h"

int nox_xxx_spellCastCleansingFlame_52D5C0(int a1, nox_object_t* a2p, nox_object_t* a3p, nox_object_t* a4p, void* a5p, int a6);

void sub_4DFE10(void* effect, nox_object_t* owner, const nox_object_t* item);
float* sub_4E0370(void* effect, nox_object_t* item, uintptr_t a3, nox_object_t* target, uintptr_t a5, float* value);
float* sub_4E0380(void* effect, nox_object_t* item, uintptr_t a3, nox_object_t* target, uintptr_t a5, float* value);
float* nox_xxx_effectDamageMultiplier_4E04C0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, float* damage);
void nox_xxx_attribContinualReplen_4E02C0(void* effect, nox_object_t* item, void* context);
void nox_xxx_confuseEffect_4E0670(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_drainMEffect_4E0740(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
void nox_xxx_sympathyEffect_4E08E0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
nox_object_t* nox_xxx_effectProjectileSpeed_4E09B0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, nox_object_t* projectile);
void nox_xxx_buff_4DFD80(void* effect, nox_object_t* owner, const nox_object_t* item);
void nox_xxx_checkPoisonProtectEnch_4DFDE0(void* effect, nox_object_t* owner, const nox_object_t* item);
int32_t nox_xxx_gripEffect_4E0480(void* effect, nox_object_t* item, uintptr_t context, nox_object_t* target, uintptr_t other, int32_t* output);
void nox_xxx_effectRegenerationNative_4E01D0(void* effect, nox_object_t* item, void* context);
void nox_xxx_stunEffect_4E04D0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_fireEffect_4E0550(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_fireRingEffect_4E05B0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_blueFREffect_4E05F0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_recoilEffect_4E0640(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_lightngEffect_4E06F0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_vampirismEffect_4E07C0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
void nox_xxx_poisonEffect_4E0850(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
int32_t nox_xxx_inversionEffect_4E03D0(void* effect, nox_object_t* item, uintptr_t context, nox_object_t* target, uintptr_t other, int32_t* output);
void sub_4DFB50(void* effect, nox_object_t* owner, const nox_object_t* item);
void sub_4DFB80(void* effect, nox_object_t* owner, const nox_object_t* item);
void nox_xxx_effectSpeedEngage_4DFC30(void* effect, nox_object_t* owner, const nox_object_t* item);
void nox_xxx_effectSpeedDisengage_4DFCA0(void* effect, nox_object_t* owner, const nox_object_t* item);
void sub_4DFD10(void* effect, nox_object_t* owner, const nox_object_t* item);
void nox_xxx_modifFireProtection_4DFD40(void* effect, nox_object_t* owner, const nox_object_t* item);
void sub_4DFDB0(void* effect, nox_object_t* owner, const nox_object_t* item);
void sub_4E0140(void* effect, nox_object_t* owner, const nox_object_t* item);
void sub_4E0170(void* effect, nox_object_t* owner, const nox_object_t* item);
int nox_xxx_enchantItemTestInventory_4DFBB0(nox_object_t* owner, uint8_t flag);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func modifierStatusEffectPointers4E04D0() [2]unsafe.Pointer {
	return [2]unsafe.Pointer{C.nox_xxx_stunEffect_4E04D0, C.nox_xxx_confuseEffect_4E0670}
}

//export nox_modifier_getColorRGB
func nox_modifier_getColorRGB(ptr unsafe.Pointer, index C.int) C.uint32_t {
	if ptr == nil || index < 0 || index >= 8 {
		return 0
	}
	cl := (*server.Modifier)(ptr).Colors[int(index)]
	return C.uint32_t(uint32(cl.R) | uint32(cl.G)<<8 | uint32(cl.B)<<16)
}

//export nox_modifier_getEffectiveness
func nox_modifier_getEffectiveness(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.Modifier)(ptr).EffectivenessIndex)
}

//export nox_modifier_getMaterial
func nox_modifier_getMaterial(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.Modifier)(ptr).MaterialIndex)
}

//export nox_modifier_getPriEnchant
func nox_modifier_getPriEnchant(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.Modifier)(ptr).PrimaryEnchantmentIndex)
}

//export nox_modifier_getDurability
func nox_modifier_getDurability(ptr unsafe.Pointer) C.uint32_t {
	if ptr == nil {
		return 0
	}
	return C.uint32_t((*server.Modifier)(ptr).Durability)
}

//export nox_modifier_getArmor
func nox_modifier_getArmor(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.Modifier)(ptr).DamageCoefficientOrArmor)
}

//export nox_modifier_getRequiredStrength
func nox_modifier_getRequiredStrength(ptr unsafe.Pointer) C.uint16_t {
	if ptr == nil {
		return 0
	}
	return C.uint16_t((*server.Modifier)(ptr).RequiredStrength)
}

//export nox_modifier_getIndex
func nox_modifier_getIndex(ptr unsafe.Pointer) C.uint32_t {
	if ptr == nil {
		return 0
	}
	// Modifier and ModifierEff intentionally share their native name-pointer
	// and uint32 index prefix.
	return C.uint32_t((*server.Modifier)(ptr).TypeInd)
}

//export nox_modifier_effect_getDefendFunc
func nox_modifier_effect_getDefendFunc(ptr unsafe.Pointer) unsafe.Pointer {
	if ptr == nil {
		return nil
	}
	return (*server.ModifierEff)(ptr).Defend.Callback
}

//export nox_modifier_effect_getAttackFunc
func nox_modifier_effect_getAttackFunc(ptr unsafe.Pointer) unsafe.Pointer {
	if ptr == nil {
		return nil
	}
	return (*server.ModifierEff)(ptr).Attack.Callback
}

//export nox_modifier_effect_getPreHitFunc
func nox_modifier_effect_getPreHitFunc(ptr unsafe.Pointer) unsafe.Pointer {
	if ptr == nil {
		return nil
	}
	return (*server.ModifierEff)(ptr).AttackPreHit.Callback
}

//export nox_modifier_effect_getAttackInt
func nox_modifier_effect_getAttackInt(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.ModifierEff)(ptr).Attack.IntArg)
}

//export nox_modifier_effect_getAttackFloat
func nox_modifier_effect_getAttackFloat(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.ModifierEff)(ptr).Attack.FloatArg)
}

//export nox_modifier_effect_getPreHitInt
func nox_modifier_effect_getPreHitInt(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.ModifierEff)(ptr).AttackPreHit.IntArg)
}

//export nox_modifier_effect_getPreHitFloat
func nox_modifier_effect_getPreHitFloat(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.ModifierEff)(ptr).AttackPreHit.FloatArg)
}

//export nox_modifier_effect_getPreDamageInt
func nox_modifier_effect_getPreDamageInt(ptr unsafe.Pointer) C.int32_t {
	if ptr == nil {
		return 0
	}
	return C.int32_t((*server.ModifierEff)(ptr).AttackPreDamage.IntArg)
}

//export nox_modifier_effect_getPreDamageFloat
func nox_modifier_effect_getPreDamageFloat(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.ModifierEff)(ptr).AttackPreDamage.FloatArg)
}

//export nox_modifier_effect_getDefendFloat
func nox_modifier_effect_getDefendFloat(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.ModifierEff)(ptr).Defend.FloatArg)
}

//export nox_modifier_effect_getEngageFloat
func nox_modifier_effect_getEngageFloat(ptr unsafe.Pointer) C.float {
	if ptr == nil {
		return 0
	}
	return C.float((*server.ModifierEff)(ptr).EngageFloatArg)
}

//export nox_modifier_effect_getIdentDescription
func nox_modifier_effect_getIdentDescription(ptr unsafe.Pointer) *C.wchar2_t {
	if ptr == nil {
		return nil
	}
	return (*C.wchar2_t)(unsafe.Pointer((*server.ModifierEff)(ptr).IdentificationDescription16()))
}

//export nox_modifier_effect_getEngageFunc
func nox_modifier_effect_getEngageFunc(ptr unsafe.Pointer) unsafe.Pointer {
	if ptr == nil {
		return nil
	}
	return (*server.ModifierEff)(ptr).Engage
}

//export nox_modifier_effect_getDisengageFunc
func nox_modifier_effect_getDisengageFunc(ptr unsafe.Pointer) unsafe.Pointer {
	if ptr == nil {
		return nil
	}
	return (*server.ModifierEff)(ptr).Disengage
}

//export nox_modifier_getColorSlot
func nox_modifier_getColorSlot(ptr unsafe.Pointer, index C.int) C.int32_t {
	if ptr == nil || index < 0 || index >= 4 {
		return 0
	}
	return C.int32_t((*server.Modifier)(ptr).ColorIndexes()[int(index)])
}

//export nox_modifier_effect_getColorRGB
func nox_modifier_effect_getColorRGB(ptr unsafe.Pointer) C.uint32_t {
	if ptr == nil {
		return 0
	}
	cl := (*server.ModifierEff)(ptr).Color
	return C.uint32_t(uint32(cl.R) | uint32(cl.G)<<8 | uint32(cl.B)<<16)
}

const modifierNativeSize = 88 + 6*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[modifierNativeSize-unsafe.Sizeof(server.Modifier{})]

const modifierEffNativeSize = 144 + 16*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[modifierEffNativeSize-unsafe.Sizeof(server.ModifierEff{})]

var (
	_ = nox_xxx_fireEffect_4E0550
	_ = nox_xxx_fireRingEffect_4E05B0
	_ = nox_xxx_blueFREffect_4E05F0
)

// The modifier tables use separate addresses for these reserved effects.

//export nullsub_22
func nullsub_22() {}

//export nullsub_36
func nullsub_36() {}

//export nullsub_38
func nullsub_38() {}

//export nullsub_39
func nullsub_39() {}

//export nullsub_40
func nullsub_40() {}

//export nullsub_41
func nullsub_41() {}

//export nullsub_42
func nullsub_42() {}

//export nullsub_43
func nullsub_43() {}

//export nullsub_44
func nullsub_44() {}

func init() {
	registerAttack := func(name string, address unsafe.Pointer, parse server.ModifierParseFunc,
		apply func(unsafe.Pointer, *nox_object_t, *nox_object_t, *nox_object_t, unsafe.Pointer),
	) {
		server.RegisterNativeModifAttackEffect(name, address, parse,
			func(effect *server.ModifierEff, item, owner, target *server.Object, context unsafe.Pointer) {
				apply(effect.C(), asObjectC(item), asObjectC(owner), asObjectC(target), context)
			})
	}
	statusEffects := modifierStatusEffectPointers4E04D0()
	server.RegisterNativeModifDamageEffect("DamageMultiplierEffect", C.nox_xxx_effectDamageMultiplier_4E04C0, server.ModEffectParseFloat,
		func(effect *server.ModifierEff, context unsafe.Pointer) {
			applyModifierDamageMultiplier4E04C0(effect, (*float32)(context))
		})
	registerAttack("FireEffect", C.nox_xxx_fireEffect_4E0550, server.ModEffectParseFloat, nox_xxx_fireEffect_4E0550)
	registerAttack("LightningEffect", C.nox_xxx_lightngEffect_4E06F0, server.ModEffectParseFloat, nox_xxx_lightngEffect_4E06F0)
	registerProjectileModifiers(C.nullsub_22, C.nox_xxx_recoilEffect_4E0640, C.nox_xxx_effectProjectileSpeed_4E09B0)
	server.RegisterNativeModifDamageEffect("ReplenishmentEffect", C.nullsub_36, server.ModEffectParseInt, func(*server.ModifierEff, unsafe.Pointer) {})

	server.RegisterModifDefendEffect("ArmorMultiplierEffect", C.sub_4E0370, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("DurabilityMultiplierEffect", C.sub_4E0380, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("ResilienceEffect", C.nullsub_40, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("InversionEffect", C.nox_xxx_inversionEffect_4E03D0, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("GripEffect", C.nox_xxx_gripEffect_4E0480, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("BreakingEffect", C.nullsub_41, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("PunctureProneEffect", C.nullsub_42, server.ModEffectParseFloat)

	registerStockModifierEffects(stockModifierAddresses{
		stun:         statusEffects[0],
		confuse:      statusEffects[1],
		fireRing:     C.nox_xxx_fireRingEffect_4E05B0,
		blueFireRing: C.nox_xxx_blueFREffect_4E05F0,
		frost:        C.nullsub_38,
		parasite:     C.nullsub_43,
		attraction:   C.nullsub_44,
		replenish:    C.nox_xxx_attribContinualReplen_4E02C0,
	})
}

//export nox_xxx_modifGetDescById_413330
func nox_xxx_modifGetDescById_413330(effectIndex int32) unsafe.Pointer {
	return GetServer().S().Modif.ModifierEffectByIndex_413330(int(effectIndex)).C()
}

//export nox_xxx_modifGetIdByName_413290
func nox_xxx_modifGetIdByName_413290(name *C.nox_cgo_const_char) int32 {
	return int32(GetServer().S().Modif.ModifierEffectIndexByName_413290(GoString(name)))
}

//export nox_xxx_getProjectileClassById_413250
func nox_xxx_getProjectileClassById_413250(typeIndex int32) unsafe.Pointer {
	return GetServer().S().Modif.WeaponDefinitionByType_413250(int(typeIndex)).C()
}

//export nox_xxx_equipClothFindDefByTT_413270
func nox_xxx_equipClothFindDefByTT_413270(typeIndex int32) unsafe.Pointer {
	return GetServer().S().Modif.ArmorDefinitionByType_413270(int(typeIndex)).C()
}

//export sub_4A5E90_A
func sub_4A5E90_A() { InitCharacterClothingColors_4A5E90() }

//export nox_xxx_fireEffect_4E0550
func nox_xxx_fireEffect_4E0550(effect unsafe.Pointer, weapon, owner, target *nox_object_t, _ unsafe.Pointer) {
	GetServer().S().ApplyFireModifier_4E0550(effect, asObjectS(weapon), asObjectS(owner), asObjectS(target))
}

//export nox_xxx_fireRingEffect_4E05B0
func nox_xxx_fireRingEffect_4E05B0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, _ unsafe.Pointer) {
	ApplyFireRingModifier_4E05B0(effect, asObjectS(weapon), asObjectS(owner), asObjectS(target))
}

//export nox_xxx_blueFREffect_4E05F0
func nox_xxx_blueFREffect_4E05F0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, _ unsafe.Pointer) {
	ApplyBlueFireRingModifier_4E05F0(effect, asObjectS(weapon), asObjectS(owner), asObjectS(target))
}
