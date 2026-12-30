package legacy

/*
#include "game2_server_bridge.h"
*/
import "C"
import (
	"unsafe"
)

var serverAccessState = (*C.nox_gui_server_access_state)(unsafe.Pointer(serverAccessWindows))

var (
	_ [unsafe.Sizeof(serverAccessWindowState{})]byte                             = [C.sizeof_nox_gui_server_access_state]byte{}
	_ [unsafe.Offsetof(serverAccessWindowState{}.selectedAccessList_6D39F0)]byte = [unsafe.Offsetof(C.nox_gui_server_access_state{}.active_list)]byte{}
)

//export nox_gui_server_access_storage
func nox_gui_server_access_storage() *C.nox_gui_server_access_state { return serverAccessState }

func init() {
	serverAccessProcC = unsafe.Pointer(C.nox_xxx_windowAccessProc_454BA0)
	serverAccessDrawC = unsafe.Pointer(C.sub_454A90)
}

//export nox_xxx_guiServerAccessLoad_4541D0
func nox_xxx_guiServerAccessLoad_4541D0(parent *C.nox_window) *C.nox_window {
	return (*C.nox_window)(openServerAccess_4541D0(asWindow(parent)).C())
}

//export sub_454A90
func sub_454A90(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerAccessTab_454A90(asWindow(w), asWindowData(d)))
}

//export nox_xxx_windowAccessProc_454BA0
func nox_xxx_windowAccessProc_454BA0(unused1 *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	handleServerAccessEvent_454BA0(int(event), uintptr(a), uintptr(b))
	return 0
}

//export sub_455770
func sub_455770() C.int { return C.int(bool2int(serverAccessHasRemoteSelection_455770())) }

//export sub_4557D0
func sub_4557D0(destroy C.int) C.int {
	return C.int(closeServerAccess_4557D0(int32(destroy)))
}

//export sub_455800
func sub_455800() *C.int {
	refreshServerAccessUI455800()
	return nil
}

//export sub_455920
func sub_455920(name *C.wchar2_t) C.int {
	return C.int(addServerAccessPlayer((*uint16)(unsafe.Pointer(name))))
}

//export sub_455950
func sub_455950(name *C.wchar2_t) { RemoveServerAccessUser_455950((*uint16)(unsafe.Pointer(name))) }

//export sub_4559B0
func sub_4559B0(name *C.wchar2_t) C.int {
	return C.int(findServerAccessPlayer_4559B0((*uint16)(unsafe.Pointer(name))))
}
