package legacy

/*
#include "sign_collide_4eab40.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideSign_4EAB40
func nox_xxx_collideSign_4EAB40(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	signCollideCall4EAB40(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
