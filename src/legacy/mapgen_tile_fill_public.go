package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_5245A0
func sub_5245A0(_ C.int, origin *C.float, columns, rows C.int) C.uintptr_t {
	position := (*mapgenWorldPoint)(unsafe.Pointer(origin))
	return C.uintptr_t(mapgenFillTileRectangle(position, int32(columns), int32(rows), mapgenPlaceFillTile))
}

//export sub_524610
func sub_524610(_ C.int, origin *C.float, rows C.int) C.uintptr_t {
	if rows <= 0 {
		return C.uintptr_t(uintptr(unsafe.Pointer(origin)))
	}
	position := (*mapgenWorldPoint)(unsafe.Pointer(origin))
	return C.uintptr_t(mapgenFillTileColumn(position, int32(rows), mapgenPlaceFillTile))
}
