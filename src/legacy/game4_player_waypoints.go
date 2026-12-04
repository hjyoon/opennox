package legacy

/*
#include "GAME4.h"
#include "GAME4_1.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

//export sub_4F7950
func sub_4F7950(unit *C.nox_object_t) { ClearPlayerWaypoints_4F7950(asObjectS(unit)) }

//export nox_xxx_playerSetCustomWP_4F79A0
func nox_xxx_playerSetCustomWP_4F79A0(unit *C.nox_object_t, x, y C.float) {
	setPlayerWaypoint(asObjectS(unit), float32(x), float32(y))
}

//export sub_4F9A80
func sub_4F9A80(unit *C.nox_object_t) C.int {
	return C.int(HasCurrentPlayerWaypoint_4F9A80(asObjectS(unit)))
}

//export sub_4F9AB0
func sub_4F9AB0(unit *C.nox_object_t) C.int {
	return C.int(AdvancePlayerTowardWaypoint_4F9AB0(asObjectS(unit)))
}

//export nox_xxx_playerCanMove_4F9BC0
func nox_xxx_playerCanMove_4F9BC0(unit *C.nox_object_t) C.int {
	return C.int(server.PlayerCanMove4F9BC0(asObjectS(unit)))
}

//export nox_xxx_playerCanAttack_4F9C40
func nox_xxx_playerCanAttack_4F9C40(unit *C.nox_object_t) C.int {
	return C.int(server.PlayerCanAttack4F9C40(asObjectS(unit)))
}

//export sub_4FA280
func sub_4FA280(weaponMask C.int) C.int {
	return C.int(server.PlayerWeaponAnimation(uint32(weaponMask)))
}
