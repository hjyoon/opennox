package legacy

/*
#include "GAME1_1.h"

*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_polygonGetDataNative
func nox_xxx_polygonGetDataNative(polygon unsafe.Pointer) unsafe.Pointer {
	return mapPolygonScript(polygon)
}

//export nox_xxx_polygonSetDataNative
func nox_xxx_polygonSetDataNative(polygon, data unsafe.Pointer) {
	setMapPolygonScriptData(polygon, data)
}

//export nox_xxx_polygonGetVertexIndicesNative
func nox_xxx_polygonGetVertexIndicesNative(polygon unsafe.Pointer) *C.uint32_t {
	return (*C.uint32_t)(mapPolygonVertices(polygon))
}

//export nox_xxx_polygonSetVertexIndicesNative
func nox_xxx_polygonSetVertexIndicesNative(polygon unsafe.Pointer, vertices *C.uint32_t) {
	setMapPolygonVertices(polygon, (*uint32)(vertices))
}

//export sub_420C40
func sub_420C40(index, original C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(addMapAngleRemap(uint32(index), uint32(original))))
}

//export sub_420C70
func sub_420C70() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(clearMapAngleRemaps()))
}

//export nox_xxx_polygon_420CA0
func nox_xxx_polygon_420CA0() *C.char {
	return (*C.char)(unsafe.Pointer(mapAngleNext(1)))
}

//export nox_xxx_polygon_420CD0
func nox_xxx_polygon_420CD0(index *C.uint32_t) *C.char {
	return (*C.char)(unsafe.Pointer(mapAngleNext(uint32(*index) + 1)))
}

//export sub_420D10
func sub_420D10() C.int {
	limit := legacyWords.nox_xxx_polygonNextAngle_587000_60356
	for index := uint32(1); index < uint32(limit); index++ {
		if mapAngleByIndex(index).Active == 0 {
			return C.int(index)
		}
	}
	legacyWords.nox_xxx_polygonNextAngle_587000_60356++
	return C.int(limit)
}

//export nox_xxx_polygonSetAngle_420D40
func nox_xxx_polygonSetAngle_420D40(x, y C.int, index C.uint, remap C.int) *C.uint {
	return (*C.uint)(unsafe.Pointer(Nox_xxx_polygonSetAngle_420D40(math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), uint32(index), uint32(remap))))
}

//export sub_421010
func sub_421010() *C.char {
	for index := uint32(1); index < mapPolygonAngleCapacity; index++ {
		mapAngleByIndex(index).Active = 0
	}
	legacyWords.nox_xxx_polygonNextAngle_587000_60356 = 1
	firstPolygon := mapPolygonByIndex(0)
	return (*C.char)(unsafe.Add(unsafe.Pointer(firstPolygon), 12))
}

//export nox_xxx_polygonGetAngle_421030
func nox_xxx_polygonGetAngle_421030(index C.int) *C.char {
	return (*C.char)(unsafe.Pointer(mapAngleByIndex(uint32(index))))
}

//export sub_421040
func sub_421040(polygon unsafe.Pointer) {
	remapMapPolygonVertices(polygon)
}

//export nox_xxx_polygonGetNext_4210A0
func nox_xxx_polygonGetNext_4210A0() *C.char {
	return (*C.char)(unsafe.Pointer(mapPolygonNext(1)))
}

//export sub_4210E0
func sub_4210E0(previous unsafe.Pointer) *C.char {
	return (*C.char)(unsafe.Pointer(mapPolygonNext((*mapPolygonRecord)(previous).Index + 1)))
}

//export sub_421130
func sub_421130() C.int {
	return C.int(nextUnusedMapPolygon())
}

//export nox_xxx_polygonGetByIdx_4214A0
func nox_xxx_polygonGetByIdx_4214A0(index C.int) *C.char {
	if uint32(index) == 0xdeadface {
		return nil
	}
	return (*C.char)(unsafe.Pointer(mapPolygonByIndex(uint32(index))))
}

//export sub_421430
func sub_421430() unsafe.Pointer {
	var result unsafe.Pointer
	release := memmap.Uint32(0x5D4594, 588076) != 0
	for index := range mapPolygonCapacity {
		polygon := mapPolygonByIndex(uint32(index))
		address := unsafe.Pointer(polygon)
		data, vertices := nox_xxx_polygonGetDataNative(address), nox_xxx_polygonGetVertexIndicesNative(address)
		result = unsafe.Pointer(vertices)
		if release {
			alloc.FreeWithCRT(data)
			alloc.FreeWithCRT(result)
		}
		nox_xxx_polygonSetDataNative(address, nil)
		nox_xxx_polygonSetVertexIndicesNative(address, nil)
		polygon.VertexCount, polygon.Index, polygon.Active = 0, 0, 0
		polygon.Handlers[0].Func, polygon.Handlers[1].Func = -1, -1
	}
	worldWordStorage.next_polygon_index = 1
	return result
}
