package legacy

/*
#include "poison_gas_trap_collide_4eb910.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collidePoisonGasTrap_4EB910
func nox_xxx_collidePoisonGasTrap_4EB910(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	poisonGasTrapCollideCall4EB910(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
