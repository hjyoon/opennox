package legacy

/*
#include "pentagram_collide_4eab20.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collidePentagram_4EAB20
func nox_xxx_collidePentagram_4EAB20(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	pentagramCollideCall4EAB20(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
