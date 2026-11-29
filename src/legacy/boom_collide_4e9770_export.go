package legacy

/*
#include "boom_collide_4e9770.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideBoom_4E9770
func nox_xxx_collideBoom_4E9770(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	boomCollideCall4E9770(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
