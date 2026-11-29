package legacy

/*
#include "death_ball_fragment_collide_4e9fe0.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideDeathBallFragment_4E9FE0
func nox_xxx_collideDeathBallFragment_4E9FE0(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	deathBallFragmentCollideCall4E9FE0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
