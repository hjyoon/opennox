package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"
#include <stdlib.h>

*/
import "C"

import (
	"unsafe"
)

//export sub_49AEA0
func sub_49AEA0() C.int { FreeClientPixelSpans_49AEA0(); return 1 }

//export sub_49CD30
func sub_49CD30(x, y, width, height, color, level C.int) {
	drawRectangleRayHalo_49CD30(int32(x), int32(y), int32(width), int32(height), int32(color), int32(level))
}

//export sub_49D1C0
func sub_49D1C0(dst unsafe.Pointer, color, size C.int) C.int {
	dispatchFloorSpanFill_49D1C0(dst, uint32(color), int32(size))
	return 0
}

//export sub_49E3C0
func sub_49E3C0(dst *C.uint32_t, color C.int, size C.uint) {
	fillRGB555FloorSpan_49E3C0(unsafe.Pointer(dst), uint32(color), int32(size))
}
