package legacy

/*
#include "game2_server_bridge.h"
#include "client__gui__servopts__advserv.h"
#include "client__gui__servopts__general.h"
*/
import "C"

import "unsafe"

func init() {
	serverGeneralProcC = unsafe.Pointer(C.nox_xxx_windowServerOptionsGeneralProc_4AD5D0)
	serverGeneralDrawC = unsafe.Pointer(C.sub_4AD570)
}

func serverGeneralWindowC() *nox_window { return (*nox_window)(serverGeneralWindow.C()) }

func serverConnectionLabel(offset uintptr, _ int32) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(serverConnectionLabelWide(offset)))
}

//export nox_xxx_gui_4AD320
func nox_xxx_gui_4AD320(parent *C.nox_window) *C.nox_window {
	return (*C.nox_window)(openServerGeneral(asWindow(parent)).C())
}

//export sub_4AD4B0
func sub_4AD4B0() C.int { return C.int(sizeServerGeneralConnectionList()) }

//export sub_4AD840
func sub_4AD840() C.int { return C.int(refreshServerGeneral4AD840()) }

//export sub_4BE2C0
func sub_4BE2C0(value C.int) C.int { return C.int(updateServerAudioFalloff(int32(value))) }
