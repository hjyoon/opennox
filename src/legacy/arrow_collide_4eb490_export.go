package legacy

/*
#include "arrow_collide_4eb490.h"
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_collideArrow_4EB490
func nox_xxx_collideArrow_4EB490(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	arrowCollideCall4EB490(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}

//export nox_server_arrowCollideDataSetOwner_4EB490
func nox_server_arrowCollideDataSetOwner_4EB490(source, owner *C.nox_object_t) {
	obj := asObjectS((*nox_object_t)(source))
	data := (*server.ArrowCollideData)(obj.CollideData)
	data.FiringOwner = asObjectS((*nox_object_t)(owner))
}
