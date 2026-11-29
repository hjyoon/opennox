package legacy

/*
#include "client__draw__doordraw.h"
#include "client__draw__maidendraw.h"
#include "client__draw__parse__parse.h"
#include "client__draw__triggerdraw.h"
#include "client__draw__weapondraw.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

//export nox_thing_door_draw
func nox_thing_door_draw(view *C.nox_draw_viewport_t, drawable *C.nox_drawable) C.int {
	return C.int(drawDoorThing(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}

//export nox_things_door_draw_parse
func nox_things_door_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseDoorDraw((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), (*byte)(unsafe.Pointer(scratch)), false))
}

//export nox_thing_maiden_draw
func nox_thing_maiden_draw(view *C.uint32_t, drawable *C.nox_drawable) C.int {
	return C.int(drawMaidenThing(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}

//export nox_thing_trigger_draw
func nox_thing_trigger_draw(view *C.nox_draw_viewport_t, drawable *C.nox_drawable) C.int {
	return C.int(drawTriggerThing(asViewport(view), asDrawable(drawable)))
}

//export nox_thing_weapon_draw
func nox_thing_weapon_draw(view *C.int, drawable *C.nox_drawable) C.int {
	sub_4B95D0(drawable)
	return nox_thing_static_draw((*C.uint32_t)(unsafe.Pointer(view)), drawable)
}

//export nox_thing_weapon_animate_draw
func nox_thing_weapon_animate_draw(view *C.int, drawable *C.nox_drawable) C.int {
	sub_4B95D0(drawable)
	return nox_thing_animate_draw((*C.uint32_t)(unsafe.Pointer(view)), drawable)
}
