package legacy

/*
#include "GAME1_2.h"
#include "GAME3_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

//export nox_client_drawable_testBuff_4356C0
func nox_client_drawable_testBuff_4356C0(dr *nox_drawable, id C.char) C.bool {
	return C.bool(asDrawable(dr).HasEnchant(server.EnchantID(id)))
}

//export sub_4C4EC0
func sub_4C4EC0(vp *nox_draw_viewport_t, dr *nox_drawable) C.char {
	return C.char(ghostCameraAlpha_4C4EC0(asViewport(vp), asDrawable(dr)))
}

//export nox_xxx_drawShinySpot_4C4F40
func nox_xxx_drawShinySpot_4C4F40(vp *nox_draw_viewport_t, dr *nox_drawable) C.short {
	return C.short(drawShinySpot_4C4F40((*noxrender.Viewport)(unsafe.Pointer(vp)), asDrawable(dr)))
}
