package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
int nox_xxx_soundPlayerDamageSound_5328B0(nox_object_t* a1, nox_object_t* a2);
int nox_xxx_damageDefaultProc_4E0B30_go(nox_object_t* target, nox_object_t* source,
	nox_object_t* weapon, int damage, int damage_type);
*/
import "C"

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var objectDamageIDs = objectDamageIdentities{
	Default:          C.nox_xxx_damageDefaultProc_4E0B30_go,
	Skeleton:         C.sub_4E23C0,
	Player:           C.nox_server_handler_PlayerDamage_4E17B0,
	Stone:            C.sub_4E24B0,
	MechGolem:        C.sub_4E24E0,
	Flammable:        C.nox_xxx_damageFlammable_4E2520,
	BlackPowder:      C.nox_xxx_damageBlackPowder_4E2560,
	Armor:            C.nox_xxx_damageArmor_4E1500,
	Weapon:           C.sub_4E14B0,
	Ball:             C.sub_4E14A0,
	MonsterGenerator: C.nox_xxx_damageMonsterGen_4E27D0,
	DefaultSound:     C.nox_xxx_soundDefaultDamageSound_532E20,
	PlayerSound:      C.nox_xxx_soundPlayerDamageSound_5328B0,
}

//export nox_object_call_damage_native
func nox_object_call_damage_native(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	target := asObjectS(targetp)
	if target == nil {
		return 0
	}
	return C.int(bool2int(target.CallDamage(
		asObjectS(sourcep), asObjectS(weaponp), int(damage), object.DamageType(damageType),
	)))
}

//export nox_server_handler_PlayerDamage_4E17B0
func nox_server_handler_PlayerDamage_4E17B0(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	return C.int(bool2int(playerDamageCall4E17B0(
		asObjectS(targetp), asObjectS(sourcep), asObjectS(weaponp),
		int32(damage), object.DamageType(damageType),
	)))
}

//export sub_4E14A0
func sub_4E14A0(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	return C.int(bool2int(server.BallDamage4E14A0(
		asObjectS(targetp), asObjectS(sourcep), asObjectS(weaponp),
		int32(damage), object.DamageType(damageType),
	)))
}

//export sub_4E14B0
func sub_4E14B0(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	return C.int(bool2int(weaponDamageCallNative4E14B0(
		asObjectS(targetp), asObjectS(sourcep), asObjectS(weaponp),
		int32(damage), object.DamageType(damageType),
	)))
}

//export nox_xxx_damageArmor_4E1500
func nox_xxx_damageArmor_4E1500(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	return C.int(bool2int(armorDamageCallNative4E1500(
		asObjectS(targetp), asObjectS(sourcep), asObjectS(weaponp),
		int32(damage), object.DamageType(damageType),
	)))
}

//export nox_xxx_damageDefaultProc_4E0B30_go
func nox_xxx_damageDefaultProc_4E0B30_go(
	targetp, sourcep, weaponp *nox_object_t,
	damage C.int,
	damageType C.int,
) C.int {
	return C.int(bool2int(defaultDamageCallNative4E0B30(
		asObjectS(targetp), asObjectS(sourcep), asObjectS(weaponp),
		int32(damage), object.DamageType(damageType),
	)))
}
