package legacy

/*
#include "cgo_const.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "client__gui__servopts__guiserv.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	ruleListProcC = unsafe.Pointer(C.sub_4CF060)
	ruleListDrawC = unsafe.Pointer(C.sub_4CEED0)
}

//export sub_4CEBA0
func sub_4CEBA0(parent *nox_window, mapName *C.char) *nox_window {
	return (*nox_window)(openServerRuleList_4CEBA0(asWindow(parent), (*byte)(unsafe.Pointer(mapName))).C())
}

//export sub_4CED40
func sub_4CED40(mapName *C.char) C.int {
	return C.int(refreshServerRuleList_4CED40((*byte)(unsafe.Pointer(mapName))))
}

//export sub_4CEED0
func sub_4CEED0(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawServerRuleList_4CEED0(asWindow(win), asWindowData(draw)))
}

func ruleListFilename(title *wchar2_t, suffixOffset uintptr) (*C.nox_cgo_const_char, func()) {
	path, free := alloc.CString(encodeRuleListFilename((*uint16)(unsafe.Pointer(title)), suffixOffset))
	return (*C.nox_cgo_const_char)(unsafe.Pointer(path)), free
}

//export sub_4CF060
func sub_4CF060(win *nox_window, event C.uint, control *nox_window, eventArg C.uintptr_t) C.int {
	return C.int(handleRuleListEvent_4CF060(int(event), uintptr(unsafe.Pointer(control)), uintptr(eventArg)))
}
