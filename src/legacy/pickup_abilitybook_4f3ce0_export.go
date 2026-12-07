package legacy

/*
#include "pickup_abilitybook_4f3ce0.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupAbilityBookExportCall4F3CE0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupAbilitybook_4F3CE0(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupAbilitybook_4F3CE0
func nox_xxx_pickupAbilitybook_4F3CE0(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupAbilityBookCall4F3CE0(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
