package legacy

/*
#include "client__draw__glowdraw.h"

*/
import "C"

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
)

//export sub_4B6770
func sub_4B6770(vp *C.int, dr *C.nox_drawable, bright, dim C.int) C.int {
	if DrawLifetimeSparkle == nil {
		return 0
	}
	return C.int(DrawLifetimeSparkle(asDrawable(dr), (*noxrender.Viewport)(unsafe.Pointer(vp)),
		noxcolor.RGBA5551(bright), noxcolor.RGBA5551(dim)))
}

//export nox_thing_red_spark_draw
func nox_thing_red_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawRedSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_blue_spark_draw
func nox_thing_blue_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawBlueSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_cyan_spark_draw
func nox_thing_cyan_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawCyanSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_green_spark_draw
func nox_thing_green_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawGreenSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_yellow_spark_draw
func nox_thing_yellow_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawYellowSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_violet_spark_draw
func nox_thing_violet_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawVioletSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_death_ball_spark_draw
func nox_thing_death_ball_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawDeathBallSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_white_spark_draw
func nox_thing_white_spark_draw(vp *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.int(drawWhiteSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr)))
}

//export nox_thing_particle_draw
func nox_thing_particle_draw(vp *C.nox_draw_viewport_t, dr *C.nox_drawable) C.int {
	return C.int(nox_thing_particle_draw_native(vp, dr))
}
