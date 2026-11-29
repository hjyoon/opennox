package legacy

/*
#include <stdint.h>

#include "GAME4_3.h"
#include "GAME5_2.h"

void nullsub_36(void);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var obeliskReplenishmentEffectID = C.nullsub_36

//export nox_xxx_rechargeItem_53C520
func nox_xxx_rechargeItem_53C520(item *nox_object_t, amount C.int) C.int {
	if server.ObeliskRechargeItem53C520(asObjectS(item), int32(amount)) {
		return 1
	}
	return 0
}

//export nox_xxx_updateObelisk_53C580
func nox_xxx_updateObelisk_53C580(obelisk *nox_object_t) C.intptr_t {
	return C.intptr_t(GetServer().S().ObeliskUpdate53C580(asObjectS(obelisk), obeliskUpdateRuntime53C580()))
}

//export nox_xxx_getRechargeRate_53C940
func nox_xxx_getRechargeRate_53C940(item *nox_object_t) C.int {
	return C.int(GetServer().S().ObeliskRechargeRate53C940(asObjectS(item), obeliskUpdateRuntime53C580()))
}

func obeliskRechargeItemC53C520(item *server.Object, amount int32) int32 {
	return int32(C.nox_xxx_rechargeItem_53C520(asObjectC(item), C.int(amount)))
}

func obeliskUpdateC53C580(obelisk *server.Object) int {
	return int(C.nox_xxx_updateObelisk_53C580(asObjectC(obelisk)))
}

func obeliskRechargeRateC53C940(item *server.Object) int32 {
	return int32(C.nox_xxx_getRechargeRate_53C940(asObjectC(item)))
}

func obeliskReplenishmentEffectC53C940() unsafe.Pointer {
	return obeliskReplenishmentEffectID
}
