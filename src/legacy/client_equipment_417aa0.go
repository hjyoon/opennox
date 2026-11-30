package legacy

/*
#include "GAME1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_clientEquipWeaponArmor_417AA0
func nox_xxx_clientEquipWeaponArmor_417AA0(opcode C.uint8_t, playerID C.int, itemType C.uint32_t, modifierIDs C.nox_equipment_modifier_ids) *nox_playerInfo {
	return (*nox_playerInfo)(equipClientPlayerItem(byte(opcode), int(playerID), uint32(itemType), (*[4]byte)(unsafe.Pointer(modifierIDs))).C())
}

//export sub_417B80
func sub_417B80(opcode C.uint8_t, playerID C.int, itemType C.uint32_t) *nox_playerInfo {
	return (*nox_playerInfo)(dequipClientPlayerItem(byte(opcode), int(playerID), uint32(itemType)).C())
}
