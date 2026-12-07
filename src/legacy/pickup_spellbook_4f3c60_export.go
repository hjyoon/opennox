package legacy

/*
#include "pickup_spellbook_4f3c60.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pickupSpellBookExportCall4F3C60(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(C.nox_xxx_pickupSpellbook_4F3C60(
		asObjectC(owner),
		asObjectC(item),
		C.int32_t(reportPickup),
		C.int32_t(reportEquip),
	))
}

//export nox_xxx_pickupSpellbook_4F3C60
func nox_xxx_pickupSpellbook_4F3C60(
	owner, item *C.nox_object_t,
	reportPickup, reportEquip C.int32_t,
) C.int32_t {
	return C.int32_t(pickupSpellBookCall4F3C60(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
		int32(reportPickup),
		int32(reportEquip),
	))
}
