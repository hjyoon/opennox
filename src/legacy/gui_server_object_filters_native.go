package legacy

/*
#include "game2_server_bridge.h"
#include "client__gui__servopts__objlst.h"
*/
import "C"

import "unsafe"

func init() {
	serverObjectFilterProcC = unsafe.Pointer(C.sub_4533D0)
	serverObjectFilterDrawC = unsafe.Pointer(C.sub_453350)
}

//export nox_xxx_guiObjlistLoad_4530C0
func nox_xxx_guiObjlistLoad_4530C0(parent *C.nox_window, classMask C.int) *C.nox_window {
	return (*C.nox_window)(openServerObjectFilters_4530C0(asWindow(parent), int32(classMask)).C())
}
