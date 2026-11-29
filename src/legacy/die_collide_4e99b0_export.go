package legacy

/*
#include "die_collide_4e99b0.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideDie_4E99B0
func nox_xxx_collideDie_4E99B0(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	dieCollideCall4E99B0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
