package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupOblivionExportCall53A9C0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_sendMsgOblivionPickup_53A9C0(
		asObjectC(owner),
		asObjectC(item),
		C.int(reportPickup),
		C.int(reportEquip),
	))
}

//export nox_xxx_sendMsgOblivionPickup_53A9C0
func nox_xxx_sendMsgOblivionPickup_53A9C0(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int,
) C.int {
	return C.int(pickupOblivionCall53A9C0(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
