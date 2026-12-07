package legacy

/*
#include "pickup_trap_4f3510.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupTrapExportCall4F3510(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupTrap_4F3510(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupTrap_4F3510
func nox_xxx_pickupTrap_4F3510(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupTrapCall4F3510(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
