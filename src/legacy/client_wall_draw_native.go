package legacy

/*
#include "GAME2_1.h"

typedef const nox_draw_viewport_t wall_const_viewport_t;
typedef const unsigned char wall_const_byte_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_client_wall_screen_position_473C10
func nox_client_wall_screen_position_473C10(view *C.wall_const_viewport_t, data *C.wall_const_byte_t, x, y *C.int) {
	wall := unsafe.Slice((*byte)(unsafe.Pointer(data)), 7)
	left, top := wallCellScreenPosition_473C42(asViewportP(unsafe.Pointer(view)), wall[5], wall[6])
	*x, *y = C.int(left), C.int(top)
}

//export nox_xxx_drawWalls_473C10
func nox_xxx_drawWalls_473C10(view *C.nox_draw_viewport_t, data unsafe.Pointer) {
	Nox_xxx_drawWalls_473C10(asViewport(view), (*server.Wall)(data))
}

//export sub_474B40
func sub_474B40(drawable *C.nox_drawable) C.int {
	return C.int(clientDrawableVisible474B40(asDrawable(drawable)))
}

//export nox_xxx_drawAllMB_475810_draw_B
func nox_xxx_drawAllMB_475810_draw_B(view *C.nox_draw_viewport_t) C.int {
	return C.int(CanDrawFloorAtViewportCenter_475A67(asViewport(view)))
}
