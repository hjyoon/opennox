package legacy

/*
#include "trap_door_collide_4eab60.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideTrapDoor_4EAB60
func nox_xxx_collideTrapDoor_4EAB60(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	trapDoorCollideCall4EAB60(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
