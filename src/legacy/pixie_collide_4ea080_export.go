package legacy

/*
#include "pixie_collide_4ea080.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collidePixie_4EA080
func nox_xxx_collidePixie_4EA080(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	pixieCollideCall4EA080(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
