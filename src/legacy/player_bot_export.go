package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME4.h"
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	playerBotUpdateID      = C.nox_xxx_updatePlayerMonsterBot_4FAB20
	playerObserverUpdateID = C.nox_xxx_updatePlayerObserver_4E62F0
)

//export nox_xxx_playerBotCreate_4FA700
func nox_xxx_playerBotCreate_4FA700(unit *nox_object_t) C.int {
	return C.int(createPlayerBot4FA700(asObjectS(unit)))
}

//export nox_xxx_updatePlayerMonsterBot_4FAB20
func nox_xxx_updatePlayerMonsterBot_4FAB20(unit *C.uint32_t) C.int {
	return C.int(updatePlayerBot4FAB20((*server.Object)(unsafe.Pointer(unit))))
}

//export nox_xxx_respawnPlayerBot_4FAC70
func nox_xxx_respawnPlayerBot_4FAC70(unit *nox_object_t) C.int {
	return C.int(asObjectS(unit).PlayerBotRespawn4FAC70(playerBotRuntime4FAB20()))
}
