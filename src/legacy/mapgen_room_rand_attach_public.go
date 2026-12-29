package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

func mapGenRoomOffsetNative(room, other *C.nox_mapgen_readonly_room_t, axis int, attach bool) C.float {
	roomGeometry := (*mapgenRoomGeometry)(unsafe.Pointer(room))
	otherGeometry := (*mapgenRoomGeometry)(unsafe.Pointer(other))
	return mapgenRoomOffset(roomGeometry, otherGeometry, axis, attach, mapgenRandomRange_526AC0)
}

//export nox_mapgenRoomRandPosXNative_521B00
func nox_mapgenRoomRandPosXNative_521B00(room, child *C.nox_mapgen_readonly_room_t) C.float {
	return mapGenRoomOffsetNative(room, child, 0, false)
}

//export nox_mapgenRoomRandPosYNative_521B30
func nox_mapgenRoomRandPosYNative_521B30(room, child *C.nox_mapgen_readonly_room_t) C.float {
	return mapGenRoomOffsetNative(room, child, 1, false)
}

//export nox_mapgenRoomAttachPosXNative_521B60
func nox_mapgenRoomAttachPosXNative_521B60(room, parent *C.nox_mapgen_readonly_room_t) C.float {
	return mapGenRoomOffsetNative(room, parent, 0, true)
}

//export nox_mapgenRoomAttachPosYNative_521B90
func nox_mapgenRoomAttachPosYNative_521B90(room, parent *C.nox_mapgen_readonly_room_t) C.float {
	return mapGenRoomOffsetNative(room, parent, 1, true)
}
