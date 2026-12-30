package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export nox_xxx_mapGenGetTopRoom_521710
func nox_xxx_mapGenGetTopRoom_521710() unsafe.Pointer {
	return unsafe.Pointer(legacyMapgenLayout.rooms.head)
}

//export nox_mapgenRoomNextNative_521720
func nox_mapgenRoomNextNative_521720(room *C.nox_mapgen_const_room_t) unsafe.Pointer {
	return unsafe.Pointer(mapgenNextListedRoom((*mapgenRoomRecord)(unsafe.Pointer(room))))
}

//export nox_xxx_mapGenAddNewRoom_521730
func nox_xxx_mapGenAddNewRoom_521730(room *C.uint32_t) C.int {
	return C.int(addMapgenListedRoom((*mapgenRoomRecord)(unsafe.Pointer(room))))
}

//export nox_mapgenRemoveRoomNative_521760
func nox_mapgenRemoveRoomNative_521760(room *C.uint8_t) C.int {
	return C.int(removeMapgenListedRoom((*mapgenRoomRecord)(unsafe.Pointer(room))))
}

//export sub_521760
func sub_521760(token C.int) C.int {
	return C.int(removeMapgenListedRoom(mapgenRoomByToken(uint32(token))))
}

//export sub_521A10
func sub_521A10(room unsafe.Pointer) {
	if room != nil {
		freeMapgenRoomRecord_521A10((*mapgenRoomRecord)(room))
	}
}

//export nox_xxx_mapGenFreeTopRoom_521A40
func nox_xxx_mapGenFreeTopRoom_521A40() *C.uint32_t {
	releaseMapgenRoomList()
	return nil
}
