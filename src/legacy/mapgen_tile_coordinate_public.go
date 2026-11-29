package legacy

/*
#include "GAME4_1.h"
#include "floor_brush_native.h"
*/
import "C"

import "unsafe"

//export sub_51D8F0
func sub_51D8F0(position *C.float2) C.int {
	return C.int(paintMapgenTile((*mapgenWorldPoint)(unsafe.Pointer(position))))
}

//export sub_51D9C0
func sub_51D9C0(x, y, dx, dy C.int, brush *C.nox_floor_brush_t) C.int {
	return C.int(mapgenPlaceTileQuarter(int32(x), int32(y), int32(dx), int32(dy), (*mapgenFloorBrush)(unsafe.Pointer(brush))))
}
