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
func nox_client_wall_screen_position_473C10(viewport *C.wall_const_viewport_t, wallRecord *C.wall_const_byte_t, screenX, screenY *C.int) {
	wallHeader := unsafe.Slice((*byte)(unsafe.Pointer(wallRecord)), wallDrawHeaderBytes)
	cellX, cellY := wallCellScreenPosition_473C42(asViewportP(unsafe.Pointer(viewport)), wallHeader[wallDrawGridXOffset], wallHeader[wallDrawGridYOffset])
	*screenX, *screenY = C.int(cellX), C.int(cellY)
}

//export nox_xxx_drawWalls_473C10
func nox_xxx_drawWalls_473C10(viewport *C.nox_draw_viewport_t, wallRecord unsafe.Pointer) {
	DrawWallSprite_473C10(asViewport(viewport), (*server.Wall)(wallRecord))
}

//export sub_474B40
func sub_474B40(drawable *C.nox_drawable) C.int {
	return C.int(clientDrawableVisible474B40(asDrawable(drawable)))
}

//export nox_xxx_drawAllMB_475810_draw_B
func nox_xxx_drawAllMB_475810_draw_B(view *C.nox_draw_viewport_t) C.int {
	return C.int(CanDrawFloorAtViewportCenter_475A67(asViewport(view)))
}
