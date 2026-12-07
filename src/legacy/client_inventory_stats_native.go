package legacy

/*
#include "client__gui__guiinv.h"
*/
import "C"

import "unsafe"

//export nox_client_inventory_total_weight_463880
func nox_client_inventory_total_weight_463880() C.int { return C.int(sumInventoryWeight_46425B()) }

//export nox_client_makePlayerStatsDlg_463880
func nox_client_makePlayerStatsDlg_463880(origin *C.int) {
	p := (*[2]int32)(unsafe.Pointer(origin))
	drawInventoryStats_463880(int(p[0]), int(p[1]))
}
