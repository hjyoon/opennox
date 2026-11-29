package legacy

/*
#include "spark_explosion_collide_4e9ac0.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_fireballCollide_4E9AC0
func nox_xxx_fireballCollide_4E9AC0(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	sparkExplosionCollideCall4E9AC0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
