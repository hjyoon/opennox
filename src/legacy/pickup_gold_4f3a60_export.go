package legacy

/*
#include <stdint.h>

#include "GAME3_2.h"
#include "pickup_gold_4f3a60.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupGoldExportCall4F3A60(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupGold_4F3A60(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupGold_4F3A60
func nox_xxx_pickupGold_4F3A60(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupGoldCall4F3A60(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
