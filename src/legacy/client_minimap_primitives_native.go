package legacy

/*
#include "GAME2_1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_cliSetMinimapZoom_472520
func nox_xxx_cliSetMinimapZoom_472520(zoom C.int) C.int {
	SetMinimapZoom(uint32(zoom))
	return zoom
}

//export sub_472540
func sub_472540(drawable *C.nox_drawable) C.int {
	return C.int(ClientMinimapZone_472540(asDrawable(drawable)))
}

//export nox_xxx_drawMinimap4Sprite_4725C0
func nox_xxx_drawMinimap4Sprite_4725C0(drawable *C.nox_drawable) {
	DrawMinimap4Sprite4725C0(asDrawable(drawable))
}

//export sub_4730D0
func sub_4730D0(at *C.int2, shape C.uchar, edge C.int) C.int {
	return C.int(drawMinimapWallShape_4730D0((*[2]int32)(unsafe.Pointer(at)), byte(shape), int32(edge)))
}

//export sub_473380
func sub_473380(x0, y0, x1, y1, color C.int) C.int {
	return C.int(drawMinimapColoredLine_473380(int32(x0), int32(y0), int32(x1), int32(y1), int32(color)))
}

//export sub_4733B0
func sub_4733B0(at *C.uint32_t) C.int {
	return C.int(drawMinimapFlag_4733B0((*[2]int32)(unsafe.Pointer(at))))
}

//export sub_473420
func sub_473420(at *C.uint32_t) C.int {
	return C.int(drawMinimapCrown_473420((*[2]int32)(unsafe.Pointer(at))))
}

//export nox_video_drawCircleRad3_4734F0
func nox_video_drawCircleRad3_4734F0(at *C.int) {
	drawMinimapBall_4734F0((*[2]int32)(unsafe.Pointer(at)))
}

//export nox_client_drawRectLines_473510
func nox_client_drawRectLines_473510(x, y, width, height C.int) C.int {
	return C.int(drawMinimapBorder_473510(int32(x), int32(y), int32(width), int32(height)))
}

//export nox_xxx_minimapDrawPoint_473570
func nox_xxx_minimapDrawPoint_473570(x, y C.int) { drawMinimapDot_473570(int32(x), int32(y), 0) }

//export sub_4735C0
func sub_4735C0(x, y C.int) { drawMinimapLocalPlayerDot_4735C0(int32(x), int32(y)) }

//export nox_xxx_drawMinimapAndLines_4738E0
func nox_xxx_drawMinimapAndLines_4738E0() C.int { return C.int(drawMinimapAndMessageLines_4738E0()) }

//export nox_xxx____setargv_11_473920
func nox_xxx____setargv_11_473920() {
	requestWorldWhiteFlash_473920()
}
