package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_playerAttackNativeData_538960
func nox_xxx_playerAttackNativeData_538960(unit *nox_object_t, update *C.nox_player_update_data_t, player *nox_playerInfo) C.int {
	return C.int(playerMeleeUpdate538960(asObjectS(unit), (*server.PlayerUpdateData)(unsafe.Pointer(update)), asPlayerS(player)))
}

//export nox_xxx_playerAttackNativeNPCData_538960
func nox_xxx_playerAttackNativeNPCData_538960(unit, weapon *nox_object_t, equipment C.uint32_t, previous, animation C.uint8_t, stored, storedAnimation *C.uint8_t) C.int {
	return C.int(npcMeleeUpdate538960(asObjectS(unit), asObjectS(weapon), uint32(equipment), uint8(previous), uint8(animation),
		(*uint8)(unsafe.Pointer(stored)), (*uint8)(unsafe.Pointer(storedAnimation))))
}
