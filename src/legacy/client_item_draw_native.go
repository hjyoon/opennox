package legacy

/*
#include "client__draw__animdraw.h"
#include "client__draw__armordraw.h"
#include "client__draw__basedraw.h"
#include "client__draw__flagdraw.h"
#include "client__draw__magicdrw.h"
#include "client__draw__parse__parse.h"
#include "client__draw__slavedraw.h"
#include "client__draw__staticdraw.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

//export nox_thing_base_draw
func nox_thing_base_draw(viewport *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawBaseThing(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_thing_armor_draw
func nox_thing_armor_draw(viewport *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawArmorThing(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_thing_armor_animate_draw
func nox_thing_armor_animate_draw(viewport *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawAnimatedArmorThing(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_thing_flag_draw
func nox_thing_flag_draw(viewport *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawTeamFlag_4B9500(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_thing_slave_draw
func nox_thing_slave_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	return C.int(drawStaticRandomThing(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_things_slave_draw_parse
func nox_things_slave_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseSlaveDraw_44C120((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), drawParserScratchC(scratch), false) == nil)
}

//export nox_thing_drain_mana_draw
func nox_thing_drain_mana_draw() C.int { return 1 }
