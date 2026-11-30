package legacy

/*
#include "client__gui__window.h"
#include "client__shell__noxworld.h"

typedef const nox_gui_server_ent_t nox_wol_const_server_t;
*/
import "C"

import (
	"image"
	"unsafe"
)

//export nox_client_gui_serverInfoBlockCheckExp_439370
func nox_client_gui_serverInfoBlockCheckExp_439370(pos *C.int2, server *C.nox_wol_const_server_t) {
	if server != nil {
		p := showWOLServerDetails(image.Pt(int(pos.field_0), int(pos.field_4)), (*Nox_gui_server_ent_t)(unsafe.Pointer(server)))
		pos.field_0, pos.field_4 = C.int(p.X), C.int(p.Y)
	}
}

//export nox_client_gui_serverInfoBlock_4394D0
func nox_client_gui_serverInfoBlock_4394D0(server *C.nox_wol_const_server_t) {
	populateWOLServerDetails((*Nox_gui_server_ent_t)(unsafe.Pointer(server)))
}
