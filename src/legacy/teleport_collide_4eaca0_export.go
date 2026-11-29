package legacy

/*
#include "teleport_collide_4eaca0.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_4EACA0
func sub_4EACA0(source, target *C.nox_object_t, collision *C.float) {
	teleportCollideCall4EACA0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
