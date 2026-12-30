package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenRoomHasTypeOneNeighborNative_5218B0
func nox_mapgenRoomHasTypeOneNeighborNative_5218B0(room *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenRoomHasTypeOneNeighbor((*mapgenRoomRecord)(unsafe.Pointer(room)), int(direction), mapgenRoomByToken)))
}

//export nox_mapgenRoomLinkNative_521900
func nox_mapgenRoomLinkNative_521900(room, neighbor *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenAddRoomLink((*mapgenRoomRecord)(unsafe.Pointer(room)),
		(*mapgenRoomRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRoomToken)))
}

//export nox_mapgenRoomLinkBothNative_521A70
func nox_mapgenRoomLinkBothNative_521A70(room, neighbor *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenLinkRoomsBoth((*mapgenRoomRecord)(unsafe.Pointer(room)),
		(*mapgenRoomRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRoomToken, mapgenOppositeRoomDirection_523960)))
}

//export sub_521A70
func sub_521A70(roomToken, neighborToken, direction C.int) C.int {
	return C.int(bool2int(mapgenLinkRoomsBoth(mapgenRoomByToken(uint32(roomToken)),
		mapgenRoomByToken(uint32(neighborToken)), int(direction), mapgenRoomToken, mapgenOppositeRoomDirection_523960)))
}

//export sub_523960
func sub_523960(direction C.int) C.int {
	return C.int(mapgenOppositeRoomDirection_523960(int(direction)))
}
