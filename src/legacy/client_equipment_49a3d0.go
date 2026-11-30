package legacy

/*
#include "GAME1.h"
#include "GAME2_3.h"
*/
import "C"

import "unsafe"

//export nox_xxx_clientEquip_49A3D0
func nox_xxx_clientEquip_49A3D0(opcode C.uint8_t, npcID C.int, itemType C.uint32_t, modifierIDs C.nox_equipment_modifier_ids) *C.char {
	return (*C.char)(equipClientNPCItem(byte(opcode), int(npcID), uint32(itemType), (*[4]byte)(unsafe.Pointer(modifierIDs))).C())
}
