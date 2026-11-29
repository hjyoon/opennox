package legacy

/*
#include "wall_reflect_spark_collide_4ea200.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideWallReflectSpark_4EA200
func nox_xxx_collideWallReflectSpark_4EA200(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	wallReflectSparkCollideCall4EA200(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
