package legacy

/*
#include "GAME2_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

//export sub_495B50
func sub_495B50(fx *C.nox_drawable_fx) {
	unlinkDrawableEffect_495B50((*client.DrawableFX)(unsafe.Pointer(fx)))
}

//export sub_495BB0
func sub_495BB0(dr *nox_drawable, view *nox_draw_viewport_t) {
	drawDrawableTrails_495BB0(asDrawable(dr), asViewport(view))
}

//export sub_495BF0
func sub_495BF0(dr *nox_drawable, fx *C.nox_drawable_fx, view *nox_draw_viewport_t) C.int {
	return C.int(drawSpriteTrail_495BF0(asDrawable(dr), (*client.DrawableFX)(unsafe.Pointer(fx)), asViewport(view)))
}

//export sub_495D00
func sub_495D00(dr *nox_drawable, fx *C.nox_drawable_fx, view *nox_draw_viewport_t) C.int {
	return C.int(drawLineTrail_495D00(asDrawable(dr), (*client.DrawableFX)(unsafe.Pointer(fx)), asViewport(view)))
}

//export sub_495FC0
func sub_495FC0(fx *C.nox_drawable_fx, dr *nox_drawable) {
	linkDrawableEffect_495FC0((*client.DrawableFX)(unsafe.Pointer(fx)), asDrawable(dr))
}
