package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
#include "cgo_const.h"

*/
import "C"

import "unsafe"

//export nox_xxx_mapGenMkSmallRoom_4D4F40
func nox_xxx_mapGenMkSmallRoom_4D4F40(theme *C.uint8_t) *C.float {
	return (*C.float)(unsafe.Pointer(legacyMapgenLayout.makeStartingRoom((*mapgenThemeAlgorithm)(unsafe.Pointer(theme)))))
}

//export sub_4D52F0
func sub_4D52F0() {
	legacyMapgenLayout.expandStartingRooms_4D52F0()
}

//export sub_4D5350
func sub_4D5350(room *C.uint8_t, depth, hallDepth, hallSize C.int, avoid *C.uint8_t) C.int {
	return legacyMapgenLayout.expandRoom_4D5350((*mapgenRoomRecord)(unsafe.Pointer(room)), depth, hallDepth, hallSize, (*mapgenRoomRecord)(unsafe.Pointer(avoid)))
}

//export sub_4D5D20
func sub_4D5D20(raw *C.nox_cgo_const_uint32) C.int {
	return chooseMapgenHallExpansion_4D5D20((*mapgenRoomGeometry)(unsafe.Pointer(raw)), activeMapgenThemeAlgorithm_74EB78())
}
