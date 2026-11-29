package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

//export nox_xxx_updateTrapDoor_53DE80
func nox_xxx_updateTrapDoor_53DE80(source *nox_object_t) {
	server.TrapDoorUpdateRaw53DE80(asObjectS(source), trapDoorUpdateRawRuntime53DE80())
}

//export nox_xxx_updateUndeadKiller_53E190
func nox_xxx_updateUndeadKiller_53E190(source *nox_object_t) {
	server.UndeadKillerUpdateRaw53E190(asObjectS(source), undeadKillerUpdateRawRuntime53E190())
}
