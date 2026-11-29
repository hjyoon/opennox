package legacy

/*
#include <stdint.h>
#include "GAME3_2.h"
#include "GAME3_3.h"

*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideDoor_4E8AC0
func nox_xxx_collideDoor_4E8AC0(
	door, unit *C.nox_object_t,
	collision *C.float,
) {
	doorCollideCall4E8AC0(
		asObjectS((*nox_object_t)(door)),
		asObjectS((*nox_object_t)(unit)),
		unsafe.Pointer(collision),
	)
}
