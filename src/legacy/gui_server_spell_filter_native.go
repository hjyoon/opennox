package legacy

/*
#include "game2_server_bridge.h"
#include "client__gui__servopts__spelllst.h"
*/
import "C"

import "unsafe"

func init() {
	serverSpellFilterProcC = unsafe.Pointer(C.sub_453C00)
	serverSpellFilterDrawC = unsafe.Pointer(C.sub_453B80)
}

//export nox_xxx_guiSpelllistLoad_453850
func nox_xxx_guiSpelllistLoad_453850(parent *C.nox_window) *C.nox_window {
	return (*C.nox_window)(openServerSpellFilter_453850(asWindow(parent)).C())
}

//export sub_453C00
func sub_453C00(window *C.nox_window, event C.int, control *C.nox_window, arg C.uintptr_t) C.int {
	handleServerSpellFilter_453C00(int(event), asWindow(control))
	return 0
}
