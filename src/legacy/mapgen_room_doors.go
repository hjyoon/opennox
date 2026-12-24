package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenGenerateDoorsNative_525510
func nox_mapgenGenerateDoorsNative_525510(theme, room *C.uint8_t) {
	generateMapgenRoomDoors_525510((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*mapgenRoomRecord)(unsafe.Pointer(room)), nil)
}

//export nox_xxx_mapgen_525510
func nox_xxx_mapgen_525510(theme, room C.int) {
	generateMapgenRoomDoors_525510((*mapgenThemeRecord)(unsafe.Pointer(mapgenThemeByToken(theme))), mapgenRoomByToken(uint32(room)), nil)
}

//export nox_xxx_mapgen_525570
func nox_xxx_mapgen_525570(_ C.int, room, neighbor, direction C.int) {
	mapgenPlaceDoorBetweenRooms(mapgenRoomByToken(uint32(room)), mapgenRoomByToken(uint32(neighbor)), direction, nil)
}

//export nox_xxx_mapgen_525690
func nox_xxx_mapgen_525690(room C.int, point *C.float2, span C.int) C.int {
	return mapgenPlaceRoomDoor(mapgenRoomByToken(uint32(room)), asMapgenWaypointPoint(point), span, 0, false, nil)
}

//export nox_xxx_mapgen_525740
func nox_xxx_mapgen_525740(room C.int, point *C.float2, span C.int) C.int {
	return mapgenPlaceRoomDoor(mapgenRoomByToken(uint32(room)), asMapgenWaypointPoint(point), span, 0, true, nil)
}

//export nox_xxx_mapgen_525830
func nox_xxx_mapgen_525830(room C.int, point *C.float2, span C.int) C.int {
	return mapgenPlaceRoomDoor(mapgenRoomByToken(uint32(room)), asMapgenWaypointPoint(point), span, 1, false, nil)
}

//export nox_xxx_mapgen_5258E0
func nox_xxx_mapgen_5258E0(room C.int, point *C.float2, span C.int) C.int {
	return mapgenPlaceRoomDoor(mapgenRoomByToken(uint32(room)), asMapgenWaypointPoint(point), span, 1, true, nil)
}
