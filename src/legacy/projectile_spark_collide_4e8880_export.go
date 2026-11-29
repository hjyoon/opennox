package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideProjectileSpark_4E8880
func nox_xxx_collideProjectileSpark_4E8880(
	projectile, other *C.nox_object_t,
	collision *C.float,
) {
	projectileSparkCollideCall4E8880(
		asObjectS((*nox_object_t)(projectile)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
