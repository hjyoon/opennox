package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_playerAttackNPCProjectileNative_538960
func nox_xxx_playerAttackNPCProjectileNative_538960(
	cowner, cweapon *nox_object_t, equipment C.uint32_t,
	previous C.uint8_t, stored *C.uint8_t,
) C.int {
	return C.int(playerAttackNPCProjectileNative538960(
		asObjectS(cowner), asObjectS(cweapon), uint32(equipment), uint8(previous),
		(*uint8)(unsafe.Pointer(stored)), playerAttackProjectileRuntimeFactory538960(),
	))
}

//export nox_xxx_playerAttackBowNative_538960
func nox_xxx_playerAttackBowNative_538960(cowner, cweapon *nox_object_t, cupdate *C.nox_player_update_data_t, equipment C.uint32_t, previous C.uint8_t) C.int {
	return C.int(playerAttackBowNative538960(asObjectS(cowner), asObjectS(cweapon),
		(*server.PlayerUpdateData)(unsafe.Pointer(cupdate)), uint32(equipment), uint8(previous), playerAttackBowRuntimeFactory538960()))
}

//export nox_xxx_shootBowCrossbow1_539BD0
func nox_xxx_shootBowCrossbow1_539BD0(owner, weapon *nox_object_t) C.int {
	if owner == nil || weapon == nil {
		return 0
	}
	return C.int(playerAttackBowShoot1_539BD0(asObjectS(owner), asObjectS(weapon), playerAttackBowRuntimeFactory538960()))
}

//export nox_xxx_shootBowCrossbow2_539D80
func nox_xxx_shootBowCrossbow2_539D80(owner, quiver, weapon *nox_object_t, flags C.uint32_t) {
	if owner == nil || weapon == nil {
		return
	}
	playerAttackBowShoot2_539D80(asObjectS(owner), asObjectS(quiver), asObjectS(weapon), uint32(flags), playerAttackBowRuntimeFactory538960())
}

//export nox_xxx_shootApplyEffects_539F40
func nox_xxx_shootApplyEffects_539F40(owner, weapon, projectile *nox_object_t) C.int {
	if owner == nil || weapon == nil || projectile == nil {
		return 0
	}
	playerAttackProjectileApplyEffects539F40(asObjectS(owner), asObjectS(weapon), asObjectS(projectile), playerAttackProjectileRuntimeFactory538960())
	return 0
}

//export nox_xxx_playerAttackThrownNative_538960
func nox_xxx_playerAttackThrownNative_538960(
	cowner, cweapon *nox_object_t, cupdate *C.nox_player_update_data_t,
	equipment C.uint32_t, previous C.uint8_t,
) C.int {
	return C.int(playerAttackThrownNative538960(
		asObjectS(cowner), asObjectS(cweapon), (*server.PlayerUpdateData)(unsafe.Pointer(cupdate)),
		uint32(equipment), uint8(previous), playerAttackThrownRuntimeFactory538960(),
	))
}
