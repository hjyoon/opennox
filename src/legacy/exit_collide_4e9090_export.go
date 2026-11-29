package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideExit_4E9090
func nox_xxx_collideExit_4E9090(
	exit, unit *C.nox_object_t,
	collision *C.float,
) {
	exitCollideCall4E9090(
		asObjectS((*nox_object_t)(exit)),
		asObjectS((*nox_object_t)(unit)),
		unsafe.Pointer(collision),
	)
}
