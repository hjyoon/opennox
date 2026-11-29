package legacy

/*
#include "undead_killer_collide_4ebd40.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideUndeadKiller_4EBD40
func nox_xxx_collideUndeadKiller_4EBD40(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	undeadKillerCollideCall4EBD40(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
