package legacy

/*
#include "webbing_collide_4ea380.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideWebbing_4EA380
func nox_xxx_collideWebbing_4EA380(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	webbingCollideCall4EA380(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
