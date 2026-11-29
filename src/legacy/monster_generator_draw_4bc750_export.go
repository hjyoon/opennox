package legacy

/*
#include "client__draw__mgendraw.h"
#include "client__draw__parse__parse.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

//export nox_thing_monster_gen_draw
func nox_thing_monster_gen_draw(vp *C.int, dr *C.nox_drawable) C.int {
	return C.int(monsterGeneratorDrawCall4BC750((*noxrender.Viewport)(unsafe.Pointer(vp)), (*client.Drawable)(unsafe.Pointer(dr))))
}

func monsterGeneratorDrawCEntry4BC750(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return int32(C.nox_thing_monster_gen_draw((*C.int)(vp.C()), (*C.nox_drawable)(dr.C())))
}

func monsterGeneratorDrawCLayout4BC750() [6]uintptr {
	return [6]uintptr{C.sizeof_nox_cond_animate_draw_data_t,
		unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.size),
		unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.images),
		unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.frame_count),
		unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.frame_delay),
		unsafe.Offsetof(C.nox_cond_animate_draw_data_t{}.animation_kind)}
}
