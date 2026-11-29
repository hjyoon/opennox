package legacy

/*
#include "crown_collide_4ebb50.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_4EBB50
func sub_4EBB50(
	crown, target *C.nox_object_t,
	collision *C.float,
) C.uintptr_t {
	return C.uintptr_t(crownCollideCall4EBB50(
		asObjectS((*nox_object_t)(crown)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	))
}
