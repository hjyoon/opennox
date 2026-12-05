package legacy

/*
#include "GAME1_1.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "client__video__draw_common.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

//export nox_xxx_drawObject_4C4770_draw
func nox_xxx_drawObject_4C4770_draw(vp *nox_draw_viewport_t, dr *nox_drawable, img unsafe.Pointer) {
	drawSpriteWithWorldLight_4C4770((*noxrender.Viewport)(unsafe.Pointer(vp)), asDrawable(dr), noxrender.ImageHandle(img))
}
