package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideProjectileGeneric_4E87B0
func nox_xxx_collideProjectileGeneric_4E87B0(
	projectile, other *C.nox_object_t,
	collision *C.float,
) {
	projectileCollideCall4E87B0(
		asObjectS((*nox_object_t)(projectile)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
