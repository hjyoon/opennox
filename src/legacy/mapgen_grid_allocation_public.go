package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export sub_520EA0
func sub_520EA0(rawTheme *C.uint8_t) C.int {
	return C.int(bool2int(allocateMapgenGrid_520EA0((*mapgenThemeAlgorithm)(unsafe.Pointer(rawTheme)))))
}

//export sub_520F80
func sub_520F80() { releaseMapgenGrid_520F80() }

//export nox_mapgenRoomAtCellNative_521290
func nox_mapgenRoomAtCellNative_521290(pos *C.int2) unsafe.Pointer {
	return unsafe.Pointer(legacyMapgenLayout.roomAtCell(int32(pos.field_0), int32(pos.field_4)))
}
