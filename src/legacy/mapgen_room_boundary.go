package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

//export nox_mapgenGenerateRoomNative_524E00
func nox_mapgenGenerateRoomNative_524E00(theme, room *C.uint8_t) {
	generateMapgenRoom_524E00((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*mapgenRoomRecord)(unsafe.Pointer(room)), nil)
}

//export nox_xxx_gen_524E00
func nox_xxx_gen_524E00(theme, room C.int) {
	generateMapgenRoom_524E00((*mapgenThemeRecord)(unsafe.Pointer(mapgenThemeByToken(theme))), mapgenRoomByToken(uint32(room)), nil)
}

//export nox_mapgenReserveAdjacentNative_524FB0
func nox_mapgenReserveAdjacentNative_524FB0(raw, other *C.uint8_t, direction C.int) C.int {
	return mapgenReserveAdjacent((*mapgenRoomRecord)(unsafe.Pointer(raw)), (*mapgenRoomRecord)(unsafe.Pointer(other)), direction, nil)
}

//export sub_524FB0
func sub_524FB0(room, neighbor, direction C.int) C.int {
	return mapgenReserveAdjacent(mapgenRoomByToken(uint32(room)), mapgenRoomByToken(uint32(neighbor)), direction, nil)
}

//export sub_5253B0
func sub_5253B0(raw *C.float) C.int {
	return mapgenWallJunction_5253B0((*mapgenWaypointPoint)(unsafe.Pointer(raw)), nil)
}
