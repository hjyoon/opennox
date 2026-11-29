package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_polygon_421660
func nox_xxx_polygon_421660(point *C.int, polygon unsafe.Pointer) C.int {
	return C.int(bool2int(mapPolygonContainsPoint((*[2]int32)(unsafe.Pointer(point)), (*mapPolygonRecord)(polygon))))
}

//export nox_xxx_polygonIsPlayerInPolygon_4217B0
func nox_xxx_polygonIsPlayerInPolygon_4217B0(point *C.int2, previous C.int) *C.nox_player_polygon_check_data {
	polygon := findMapPolygonAt((*[2]int32)(unsafe.Pointer(point)), uint32(previous), false)
	return (*C.nox_player_polygon_check_data)(unsafe.Pointer(polygon))
}

//export nox_xxx_polygonGetIdxA_421790
func nox_xxx_polygonGetIdxA_421790(point *C.int2, previous C.int) C.int {
	polygon := findMapPolygonAt((*[2]int32)(unsafe.Pointer(point)), uint32(previous), false)
	if polygon == nil {
		return 0
	}
	return C.int(polygon.Index)
}

//export sub_421880
func sub_421880(point *C.int2, polygon unsafe.Pointer, radius C.float) C.int {
	return C.int(bool2int(mapPolygonNearPoint((*[2]int32)(unsafe.Pointer(point)), (*mapPolygonRecord)(polygon), float32(radius))))
}

//export sub_421990
func sub_421990(point *C.int2, radius C.float, previous C.int) *C.int {
	polygon := findMapPolygonNearPoint((*[2]int32)(unsafe.Pointer(point)), float32(radius), uint32(previous))
	return (*C.int)(unsafe.Pointer(polygon))
}

//export sub_421F10
func sub_421F10(point *C.int, previous C.int) *C.uchar {
	polygon := findMapPolygonAt((*[2]int32)(unsafe.Pointer(point)), uint32(previous), true)
	return (*C.uchar)(unsafe.Pointer(polygon))
}

//export sub_421B10
func sub_421B10() *C.uint32_t {
	sub_421430()
	sub_421010()
	result := sub_420C70()
	*memmap.PtrUint32(0x5D4594, 588076) = 1
	*memmap.PtrUint16(0x5D4594, polygonDraftCount) = 0
	return result
}

//export sub_421B40
func sub_421B40(index *C.uint32_t) C.int {
	count := memmap.Uint16(0x5D4594, polygonDraftCount)
	for i := range count {
		if memmap.Uint32(0x5D4594, polygonDraftVertices+4*uintptr(i)) == uint32(*index) {
			return 1
		}
	}
	return 0
}
