package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenMakeRoomStruct_521940
func nox_xxx_mapGenMakeRoomStruct_521940(width, height C.int) *C.float {
	return (*C.float)(unsafe.Pointer(allocateMapgenRoom(int32(width), int32(height))))
}

//export nox_mapgenPrepareRoomNative_521990
func nox_mapgenPrepareRoomNative_521990(theme *C.uint8_t) *C.float {
	return (*C.float)(unsafe.Pointer(prepareMapgenRoom((*mapgenRoomThemeDimensions)(unsafe.Pointer(theme)))))
}
