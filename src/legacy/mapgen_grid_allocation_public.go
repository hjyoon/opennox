package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export sub_520EA0
func sub_520EA0(rawTheme *C.uint8_t) C.int {
	return C.int(bool2int(allocateMapgenGrid((*mapgenThemeBounds)(unsafe.Pointer(rawTheme)))))
}

//export sub_520F80
func sub_520F80() { releaseMapgenGrid() }

//export nox_mapgenRoomAtCellNative_521290
func nox_mapgenRoomAtCellNative_521290(pos *C.int2) unsafe.Pointer {
	cell := mapgenCurrentGrid().at(int32(pos.field_0), int32(pos.field_4))
	if cell == nil || cell.room == 0 {
		return nil
	}
	return resolveMapgenPointer(uintptr(cell.room))
}
