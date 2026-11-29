package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collidePlayer_4E8460
func nox_xxx_collidePlayer_4E8460(player, other *C.nox_object_t, collision *C.float) {
	playerCollideCall4E8460(
		asObjectS((*nox_object_t)(player)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
