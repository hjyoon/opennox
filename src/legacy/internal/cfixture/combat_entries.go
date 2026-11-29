package cfixture

/*
#include "GAME3_3.h"
#include "GAME4_3.h"

typedef int (*pre_hit_entry)(nox_object_t*, nox_object_t*, nox_object_t*, void*);
typedef int (*item_attack_entry)(nox_object_t*, nox_object_t*, void*);
_Static_assert(_Generic(&nox_xxx_playerPreAttackEffects_538290, pre_hit_entry: 1, default: 0), "pre-hit ABI");
_Static_assert(_Generic(&nox_xxx_itemApplyAttackEffect_538840, item_attack_entry: 1, default: 0), "item attack ABI");

static int call_pre_hit_native(bool indirect, nox_object_t* target, nox_object_t* owner, nox_object_t* weapon, void* attack) {
	pre_hit_entry volatile entry = nox_xxx_playerPreAttackEffects_538290;
	return indirect ? entry(target, owner, weapon, attack) : nox_xxx_playerPreAttackEffects_538290(target, owner, weapon, attack);
}

static int call_item_attack_native(bool indirect, nox_object_t* weapon, nox_object_t* owner, void* attack) {
	item_attack_entry volatile entry = nox_xxx_itemApplyAttackEffect_538840;
	return indirect ? entry(weapon, owner, attack) : nox_xxx_itemApplyAttackEffect_538840(weapon, owner, attack);
}

typedef void (*player_damage_carry_entry)(nox_object_t*, int32_t*, float);
_Static_assert(_Generic(&nox_xxx_playerDecrementHPMana_4E20F0, player_damage_carry_entry: 1, default: 0), "player damage carry ABI");

static void player_damage_carry_call(nox_object_t* target, int32_t* output, float amount) {
	player_damage_carry_entry entry = nox_xxx_playerDecrementHPMana_4E20F0;
	entry(target, output, amount);
}

typedef double (*player_damage_electric_scale_entry)(nox_object_t*);
typedef int (*player_damage_block_wear_entry)(nox_object_t*, nox_object_t*, nox_object_t*, uint32_t, float, int);
_Static_assert(_Generic(&sub_4E2220, player_damage_electric_scale_entry: 1, default: 0), "electric armor scale ABI");
_Static_assert(_Generic(&sub_4E22A0, player_damage_block_wear_entry: 1, default: 0), "weapon block wear ABI");
_Static_assert(_Generic(&sub_4E2330, player_damage_block_wear_entry: 1, default: 0), "armor block wear ABI");

static double player_damage_guard_call(nox_object_t* target, nox_object_t* source,
	nox_object_t* weapon, int* weapon_broken, int* armor_broken) {
	player_damage_electric_scale_entry scale = sub_4E2220;
	player_damage_block_wear_entry weapon_wear = sub_4E22A0;
	player_damage_block_wear_entry armor_wear = sub_4E2330;
	double value = scale(target);
	*weapon_broken = weapon_wear(target, source, weapon, 2, 0, 0);
	*armor_broken = armor_wear(target, source, weapon, 2, 0, 0);
	return value;
}

typedef void (*scorch_entry)(float*, int);
typedef int (*scorch_init_entry)(void);
_Static_assert(_Generic(&nox_xxx_sMakeScorch_537AF0, scorch_entry: 1, default: 0), "scorch ABI");
_Static_assert(_Generic(&nox_xxx_scorchInit_537BD0, scorch_init_entry: 1, default: 0), "scorch init ABI");

static void call_scorch_indirect(float* point, int kind) {
	scorch_entry volatile entry = nox_xxx_sMakeScorch_537AF0;
	entry(point, kind);
}
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func PreHitEffectC538290(indirect bool, target, owner, weapon *server.Object, attack unsafe.Pointer) int {
	return int(C.call_pre_hit_native(C.bool(indirect), (*C.nox_object_t)(target.CObj()),
		(*C.nox_object_t)(owner.CObj()), (*C.nox_object_t)(weapon.CObj()), attack))
}

func ItemAttackEffectC538840(indirect bool, weapon, owner *server.Object, attack unsafe.Pointer) int {
	return int(C.call_item_attack_native(C.bool(indirect), (*C.nox_object_t)(weapon.CObj()),
		(*C.nox_object_t)(owner.CObj()), attack))
}

func PlayerDamageCarry4E20F0(target *server.Object, output *int32, amount float32) {
	C.player_damage_carry_call((*C.nox_object_t)(target.CObj()), (*C.int32_t)(output), C.float(amount))
}

func PlayerDamageGuard4E2220(target, source, weapon *server.Object) (float64, int, int) {
	var weaponBroken, armorBroken C.int
	scale := C.player_damage_guard_call((*C.nox_object_t)(target.CObj()), (*C.nox_object_t)(source.CObj()),
		(*C.nox_object_t)(weapon.CObj()), &weaponBroken, &armorBroken)
	return float64(scale), int(weaponBroken), int(armorBroken)
}

func MakeScorch537AF0(pos *types.Pointf, kind int, indirect bool) {
	p := (*C.float)(unsafe.Pointer(pos))
	if indirect {
		C.call_scorch_indirect(p, C.int(kind))
	} else {
		C.nox_xxx_sMakeScorch_537AF0(p, C.int(kind))
	}
}

func ScorchInit537BD0() int {
	return int(C.nox_xxx_scorchInit_537BD0())
}
