package legacy

/*
#include "teleport_wake_collide_4eae30.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideTeleportWake_4EAE30
func nox_xxx_collideTeleportWake_4EAE30(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	teleportWakeCollideCall4EAE30(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
