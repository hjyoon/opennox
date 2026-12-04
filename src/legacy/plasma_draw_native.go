package legacy

/*
#include "GAME3_1.h"
#include "client__draw__fx.h"
#include "client__draw__plasma.h"
*/
import "C"

import "unsafe"

//export sub_4BA230
func sub_4BA230(direction, fromX, fromY, toX, toY C.int) C.int {
	return C.int(drawPlasmaPaths_4BA230(int32(direction), int32(fromX), int32(fromY), int32(toX), int32(toY)))
}

//export sub_4BA8B0
func sub_4BA8B0(from, to, lane *C.int) C.char {
	return C.char(storePlasmaSegment_4BA8B0((*plasmaCurvePoint)(unsafe.Pointer(from)), (*plasmaCurvePoint)(unsafe.Pointer(to)), int(*lane)))
}

//export nox_thing_plasma_draw
func nox_thing_plasma_draw(view *C.int, drawable *nox_drawable) C.int {
	return C.int(drawPlasma(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}
