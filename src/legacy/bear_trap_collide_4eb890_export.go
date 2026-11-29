package legacy

/*
#include "bear_trap_collide_4eb890.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideBearTrap_4EB890
func nox_xxx_collideBearTrap_4EB890(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	bearTrapCollideCall4EB890(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
