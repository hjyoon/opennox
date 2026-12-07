package legacy

/*
#include "pickup_ankh_tradable_4f3dd0.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupAnkhTradableExportCall4F3DD0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupAnkhTradable_4F3DD0(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupAnkhTradable_4F3DD0
func nox_xxx_pickupAnkhTradable_4F3DD0(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupAnkhTradableCall4F3DD0(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
