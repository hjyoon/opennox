package legacy

/*
#include "unit_order_533900.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func unitOrderExportCall533900(owner, creature *server.Object, order int32) {
	C.nox_xxx_orderUnit_533900(asObjectC(owner), asObjectC(creature), C.int32_t(order))
}

//export nox_xxx_orderUnit_533900
func nox_xxx_orderUnit_533900(owner, creature *C.nox_object_t, order C.int32_t) {
	unitOrderCall533900(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(creature)),
		uint32(order),
	)
}
