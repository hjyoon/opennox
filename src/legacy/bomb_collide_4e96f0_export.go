package legacy

/*
#include "bomb_collide_4e96f0.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideBomb_4E96F0
func nox_xxx_collideBomb_4E96F0(
	bomb, other *C.nox_object_t,
	collision *C.float,
) {
	bombCollideCall4E96F0(
		asObjectS((*nox_object_t)(bomb)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
