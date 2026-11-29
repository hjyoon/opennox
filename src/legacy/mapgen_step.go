package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenGenerateBackdrop(theme *C.uint8_t) {
	half := mapgenThemeHalfGrid()
	size := C.int(2*half + 1)
	room := unsafe.Pointer(nox_xxx_mapGenMakeRoomStruct_521940(size, size))
	start := C.float(float64(-half) * 32.526913)
	pos := C.float2{field_0: start, field_4: start}
	nox_xxx_mapGenSetRoomPos_521880((*C.uint32_t)(room), &pos)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		other := (*mapgenRoomGeometry)(unsafe.Pointer(node))
		position := (*C.float2)(unsafe.Pointer(&other.position[0]))
		width := C.float(math.Float32frombits(uint32(other.dimensions[0])))
		height := C.float(math.Float32frombits(uint32(other.dimensions[1])))
		nox_mapgenAddOccupiedRectNative_521BC0((*C.uint8_t)(room), position, width, height)
	}
	selectMapgenBackdrop(theme, (*C.uint8_t)(room))
	C.nox_mapgenGenerateRoomNative_524E00(theme, (*C.uint8_t)(room))
	C.nox_mapgenPopulateDecorNative_522340(theme, (*C.uint8_t)(room))
	sub_521A10(room)
}

func mapgenBuildRooms(theme *C.uint8_t) C.int {
	makeMapgenStartingRoom(theme)
	if nox_xxx_mapGen_InPrefab1_525D20(theme) == 0 {
		return 2
	}
	mapgenExpandStartingRooms()
	if nox_xxx_mapGen_InPrefab2_5266F0(theme) == 0 {
		return 2
	}
	if nox_xxx_mapGenPlacePrefabs_526830(theme) == 0 {
		return 0
	}
	root := mapgenRankedRoomByToken(mapArchive.roomHead)
	mapgenComputeRoomDistances(root, nil, 0)
	mapgenClassifyRooms(root)
	if memmap.Uint32(0x5D4594, 1549980) != 0 {
		mapgenGenerateBackdrop(theme)
	}
	if assignMapgenRoomDecor(theme) == 0 {
		return 2
	}
	for _, roomType := range [...]bool{true, false} {
		for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
			room := unsafe.Pointer(node)
			if mapgenIsHall(uint32((*mapgenRoomGeometry)(room).kind)) == roomType {
				nox_xxx_mapGenSetFlags_5235F0(C.char(-100))
				C.nox_mapgenGenerateRoomNative_524E00(theme, (*C.uint8_t)(room))
			}
		}
	}
	nox_mapgenConnectRoomLinesNative_522D30(theme)
	nox_xxx_mapgen_Doors_4D4790()
	nox_mapgenConnectRoomPointsNative_522F40(theme)
	nox_mapgenFinishPopulateNative_5228B0(theme)
	return 1
}

//export nox_xxx_mapGenStep_4D44E0
func nox_xxx_mapGenStep_4D44E0() C.int {
	return runMapgenStep(mapgenBuildRooms)
}
