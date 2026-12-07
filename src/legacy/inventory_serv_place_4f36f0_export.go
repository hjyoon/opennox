package legacy

/*
#include "inventory_serv_place_4f36f0.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func inventoryServPlaceCall4F36F0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PlaceInventoryItemRaw_4F36F0(owner, item, reportPickup, reportEquip)
}

func inventoryServPlaceExportCall4F36F0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_inventoryServPlace_4F36F0(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_inventoryServPlace_4F36F0
func nox_xxx_inventoryServPlace_4F36F0(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(inventoryServPlaceCall4F36F0(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
