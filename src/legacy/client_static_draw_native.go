package legacy

/*
#include "cgo_const.h"
#include "client__draw__parse__parse.h"
#include "client__draw__staticdraw.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

//export nox_xxx_spriteLoadStaticRandomData_44C000
func nox_xxx_spriteLoadStaticRandomData_44C000(scratch *C.char, file *C.nox_memfile) *C.nox_static_random_draw_data_t {
	return (*C.nox_static_random_draw_data_t)(unsafe.Pointer(loadStaticRandomDrawData((*byte)(unsafe.Pointer(scratch)), asMemfile(file), false)))
}

//export get_animation_kind_id_44B4C0
func get_animation_kind_id_44B4C0(name *C.nox_cgo_const_char) C.int {
	return C.int(client.ParseAnimKind(GoString((*C.char)(unsafe.Pointer(name)))))
}

//export nox_thing_static_draw
func nox_thing_static_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	data := (*C.nox_static_draw_data_t)(drawable.field_76)
	if data != nil && (drawable.flags28&0x40000 == 0 || drawable.flags30&0x1000000 != 0) {
		nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(viewport)), drawable, unsafe.Pointer(data.image))
	}
	return 1
}

//export nox_thing_static_random_draw
func nox_thing_static_random_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	data := (*C.nox_static_random_draw_data_t)(drawable.field_76)
	if data != nil && data.images != nil && drawable.field_77 < C.uint32_t(data.count) {
		image := unsafe.Slice(data.images, int(data.count))[drawable.field_77]
		nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(viewport)), drawable, unsafe.Pointer(image))
	}
	return 1
}

//export nox_things_static_draw_parse
func nox_things_static_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseStaticDraw((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), (*byte)(unsafe.Pointer(scratch)), false))
}

//export nox_things_static_random_draw_parse
func nox_things_static_random_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseStaticRandomDraw((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), (*byte)(unsafe.Pointer(scratch)), false))
}

var (
	_ [C.sizeof_nox_static_draw_data_t]byte                                  = [unsafe.Sizeof(staticDrawRecord{})]byte{}
	_ [C.sizeof_nox_static_random_draw_data_t]byte                           = [unsafe.Sizeof(randomDrawRecord{})]byte{}
	_ [C.sizeof_nox_animate_draw_data_t]byte                                 = [unsafe.Sizeof(animatedDrawRecord{})]byte{}
	_ [C.sizeof_nox_cond_animate_draw_data_t]byte                            = [unsafe.Sizeof(conditionalDrawRecord{})]byte{}
	_ [unsafe.Offsetof(C.nox_static_draw_data_t{}.image)]byte                = [unsafe.Offsetof(staticDrawRecord{}.image)]byte{}
	_ [unsafe.Offsetof(C.nox_static_random_draw_data_t{}.images)]byte        = [unsafe.Offsetof(randomDrawRecord{}.images)]byte{}
	_ [unsafe.Offsetof(C.nox_animate_draw_data_t{}.animation_kind)]byte      = [unsafe.Offsetof(animatedDrawRecord{}.animationKind)]byte{}
	_ [unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.animation_kind)]byte = [unsafe.Offsetof(conditionalDrawRecord{}.animationKind)]byte{}
)
