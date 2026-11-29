package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenRoomHasTypeOneNeighborNative_5218B0
func nox_mapgenRoomHasTypeOneNeighborNative_5218B0(room *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenRoomHasTypeOneNeighbor((*mapgenRoomLinkRecord)(unsafe.Pointer(room)), int(direction), mapgenResolveRoomLinkRecord)))
}

//export nox_mapgenRoomLinkNative_521900
func nox_mapgenRoomLinkNative_521900(room, neighbor *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenAddRoomLink((*mapgenRoomLinkRecord)(unsafe.Pointer(room)),
		(*mapgenRoomLinkRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRegisterRoomLinkRecord)))
}

//export nox_mapgenRoomLinkBothNative_521A70
func nox_mapgenRoomLinkBothNative_521A70(room, neighbor *C.uint8_t, direction C.int) C.int {
	return C.int(bool2int(mapgenLinkRoomsBoth((*mapgenRoomLinkRecord)(unsafe.Pointer(room)),
		(*mapgenRoomLinkRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRegisterRoomLinkRecord, mapgenOppositeRoomDirection)))
}

//export sub_521A70
func sub_521A70(roomToken, neighborToken, direction C.int) C.int {
	return C.int(bool2int(mapgenLinkRoomsBoth(mapgenResolveRoomLinkRecord(uint32(roomToken)),
		mapgenResolveRoomLinkRecord(uint32(neighborToken)), int(direction), mapgenRegisterRoomLinkRecord, mapgenOppositeRoomDirection)))
}

//export sub_523960
func sub_523960(direction C.int) C.int {
	return C.int(mapgenOppositeRoomDirection(int(direction)))
}
