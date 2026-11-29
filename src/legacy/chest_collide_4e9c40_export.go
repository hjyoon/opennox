package legacy

/*
#include <stdint.h>
#include "chest_collide_4e9c40.h"

*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideChest_4E9C40
func nox_xxx_collideChest_4E9C40(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	chestCollideCall4E9C40(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
