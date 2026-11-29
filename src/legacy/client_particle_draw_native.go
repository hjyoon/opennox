package legacy

/*
#include "client__draw__harpoondraw.h"
#include "client__draw__lvupdraw.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_thing_harpoon_draw
func nox_thing_harpoon_draw(view *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawStaticRandomThing(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}

//export nox_thing_harpoon_rope_draw
func nox_thing_harpoon_rope_draw(view *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawHarpoonRopeThing(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}

//export nox_thing_falling_sparks_draw_4B7740
func nox_thing_falling_sparks_draw_4B7740(typeID C.int, view *C.nox_draw_viewport_t, drawable *C.nox_drawable) *C.uint32_t {
	file := CString(`C:\NoxPost\src\client\Draw\LvUpDraw.c`)
	var last *nox_drawable
	for i := 0; i < 2; i++ {
		x := int32(drawable.pos.x) + nox_common_randomIntMinMax_415FF0(-15, 15, file, 35)
		y := int32(drawable.pos.y) + nox_common_randomIntMinMax_415FF0(-15, 15, file, 36)
		z := uint16(y - int32(view.field_5))
		v := nox_common_randomIntMinMax_415FF0(8, 12, file, 40)
		spawn := C.int2{field_0: C.int(x), field_4: C.int(y)}
		origin := C.int2{field_0: C.int(drawable.pos.x), field_4: C.int(drawable.pos.y)}
		last = sub_499950(typeID, &spawn, &origin, C.ushort(z), C.char(-v))
	}
	return (*C.uint32_t)(unsafe.Pointer(last))
}
