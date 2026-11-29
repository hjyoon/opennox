package legacy

/*
#include "spark_collide_4ea300.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideSpark_4EA300
func nox_xxx_collideSpark_4EA300(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	sparkCollideCall4EA300(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
