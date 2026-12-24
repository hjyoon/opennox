package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export nox_mapgenResetRoomRankingNative
func nox_mapgenResetRoomRankingNative() { legacyMapgenLayout.resetRanking() }

//export nox_mapgenRoomSortedPrevNative_525C90
func nox_mapgenRoomSortedPrevNative_525C90(room *C.nox_mapgen_readonly_room_t) *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(mapgenPreviousSortedRoom((*mapgenRoomRecord)(unsafe.Pointer(room)))))
}

//export nox_mapgenRoomSortedNextNative_525C90
func nox_mapgenRoomSortedNextNative_525C90(room *C.nox_mapgen_readonly_room_t) *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(mapgenNextSortedRoom((*mapgenRoomRecord)(unsafe.Pointer(room)))))
}

//export nox_mapgenFarthestRoomNative_5259E0
func nox_mapgenFarthestRoomNative_5259E0() *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(legacyMapgenLayout.ranking.farthest))
}

//export nox_mapgenMaxRoomDistanceNative_5259D0
func nox_mapgenMaxRoomDistanceNative_5259D0() C.float {
	return C.float(legacyMapgenLayout.ranking.maxDistance)
}

//export nox_mapgenSortedRoomHeadNative_525C90
func nox_mapgenSortedRoomHeadNative_525C90() *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(legacyMapgenLayout.ranking.head))
}

//export nox_mapgenComputeRoomDistancesNative_5259F0
func nox_mapgenComputeRoomDistancesNative_5259F0(room, parent *C.uint8_t, distance C.float) {
	mapgenComputeRoomDistances((*mapgenRoomRecord)(unsafe.Pointer(room)), (*mapgenRoomRecord)(unsafe.Pointer(parent)), float32(distance))
}

//export sub_5259F0
func sub_5259F0(room, parent C.int, distance C.float) {
	mapgenComputeRoomDistances(mapgenRoomByToken(uint32(room)), mapgenRoomByToken(uint32(parent)), float32(distance))
}

//export nox_mapgenFindFarthestRoomNative_525BF0
func nox_mapgenFindFarthestRoomNative_525BF0(room *C.uint8_t) {
	legacyMapgenLayout.findFarthestRoom((*mapgenRoomRecord)(unsafe.Pointer(room)))
}

//export sub_525BF0
func sub_525BF0(token C.int) {
	legacyMapgenLayout.findFarthestRoom(mapgenRoomByToken(uint32(token)))
}

//export nox_mapgenSortRoomsNative_525C90
func nox_mapgenSortRoomsNative_525C90() *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(legacyMapgenLayout.sortRooms()))
}

//export sub_525C90
func sub_525C90() *C.float {
	legacyMapgenLayout.sortRooms()
	return nil
}

//export nox_mapgenClassifyRoomsNative_525AF0
func nox_mapgenClassifyRoomsNative_525AF0(root *C.uint8_t) *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(legacyMapgenLayout.classifyRooms((*mapgenRoomRecord)(unsafe.Pointer(root)))))
}

//export sub_525AF0
func sub_525AF0(token C.int) *C.float {
	return (*C.float)(unsafe.Pointer(legacyMapgenLayout.classifyRooms(mapgenRoomByToken(uint32(token)))))
}
