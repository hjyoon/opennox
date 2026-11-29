package legacy

/*
#include "wall_reflect_collide_4e9d80.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideSulphurShot2_4E9D80
func nox_xxx_collideSulphurShot2_4E9D80(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	wallReflectCollideCall4E9D80(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}

//export nox_xxx_collideSulphurShot_4E9E50
func nox_xxx_collideSulphurShot_4E9E50(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	yellowStarShotCollideCall4E9E50(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
