package legacy

/*
#include "client__gui__window.h"
#include "client__shell__noxworld.h"

*/
import "C"

import "unsafe"

//export nox_gui_wol_newServerLine_43B7C0
func nox_gui_wol_newServerLine_43B7C0(raw *C.nox_gui_server_ent_t) {
	addWOLServerRow((*Nox_gui_server_ent_t)(unsafe.Pointer(raw)))
}

func init() { wolMapRowEventC = unsafe.Pointer(C.nox_xxx_windowMultiplayerSub_439E70) }
