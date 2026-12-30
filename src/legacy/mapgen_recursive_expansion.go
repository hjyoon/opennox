package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenFillRoom_4D53B0
func nox_xxx_mapGenFillRoom_4D53B0(room *C.uint8_t, depth, hallDepth, hallWidth C.int, avoid *C.uint8_t) C.int {
	return legacyMapgenLayout.expandOrdinaryRoom_4D53B0((*mapgenRoomRecord)(unsafe.Pointer(room)), depth, hallDepth, hallWidth, (*mapgenRoomRecord)(unsafe.Pointer(avoid)))
}

//export sub_4D5630
func sub_4D5630(parent *C.uint8_t, depth, hallDepth, width C.int, avoid *C.uint8_t) C.int {
	return legacyMapgenLayout.expandHall_4D5630((*mapgenRoomRecord)(unsafe.Pointer(parent)), depth, hallDepth, width, (*mapgenRoomRecord)(unsafe.Pointer(avoid)))
}
