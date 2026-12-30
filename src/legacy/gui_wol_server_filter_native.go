package legacy

/*
#include "GAME2_2.h"
#include "client__gui__window.h"

typedef const void* nox_wol_filter_const_data;
*/
import "C"

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"unsafe"
)

func init() { wolFilterProcC = unsafe.Pointer(C.nox_xxx_windowMplayFilterProc_489E70) }

//export sub_489870
func sub_489870() C.int { return C.int(HideWOLFilter_489870()) }

//export nox_xxx_checkSomeFlagsOnJoin_4899C0
func nox_xxx_checkSomeFlagsOnJoin_4899C0(raw *C.nox_gui_server_ent_t) C.int {
	return C.int(EvaluateLobbyFilter_4899C0((*Nox_gui_server_ent_t)(unsafe.Pointer(raw))))
}

//export sub_489B80
func sub_489B80(parent *nox_window) *nox_window {
	return (*nox_window)(NewWOLFilter_489B80(asWindow(parent), ConnectionMode_43AF70() == 1).C())
}

//export sub_489DC0
func sub_489DC0() { showWOLFilterOptions_489DC0() }

//export nox_xxx_windowMplayFilterProc_489E70
func nox_xxx_windowMplayFilterProc_489E70(win *nox_window, event C.int, eventArg, unused C.uintptr_t) C.int {
	return C.int(handleWOLFilterEvent(int(event), AsWindowP(alloc.PointerFromNativeWord(uintptr(eventArg)))))
}

//export sub_489FB0
func sub_489FB0() C.int { return C.int(DestroyWOLFilter_489FB0()) }

//export sub_489FF0
func sub_489FF0(index, mode C.int, setup C.nox_wol_filter_const_data) C.int {
	return C.int(StoreServerBrowserFilter_489FF0(int32(index), int32(mode), *(*WOLServerFilter)(unsafe.Pointer(setup))))
}
