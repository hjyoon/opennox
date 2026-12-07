package legacy

/*
#include <stdint.h>

#include "GAME3_2.h"
#include "GAME4_3.h"
#include "pickup_ammo_4f3b00.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupAmmoExportCall4F3B00(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupAmmo_4F3B00(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupAmmo_4F3B00
func nox_xxx_pickupAmmo_4F3B00(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupAmmoCall4F3B00(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
