package legacy

/*
#include "GAME1_1.h"

*/
import "C"

import (
	"math"
	"unsafe"
)

//export nox_xxx_polygonGetDataNative
func nox_xxx_polygonGetDataNative(polygon unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(mapPolygonScript(polygon))
}

//export nox_xxx_polygonSetDataNative
func nox_xxx_polygonSetDataNative(polygon, data unsafe.Pointer) {
	setMapPolygonScriptData(polygon, (*mapPolygonScriptNames)(data))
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
	return (*C.uint32_t)(unsafe.Pointer(addMapPolygonVertexRemap_420C40(uint32(index), uint32(original))))
}

//export sub_420C70
func sub_420C70() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(clearMapPolygonVertexRemaps_420C70()))
}

//export nox_xxx_polygon_420CA0
func nox_xxx_polygon_420CA0() *C.char {
	return (*C.char)(unsafe.Pointer(nextMapPolygonVertex(1)))
}

//export nox_xxx_polygon_420CD0
func nox_xxx_polygon_420CD0(index *C.uint32_t) *C.char {
	return (*C.char)(unsafe.Pointer(nextMapPolygonVertex(uint32(*index) + 1)))
}

//export sub_420D10
func sub_420D10() C.int {
	limit := legacyWords.nextMapPolygonVertexIndex_595BC4
	for index := uint32(1); index < uint32(limit); index++ {
		if mapPolygonVertexByIndex(index).Active == 0 {
			return C.int(index)
		}
	}
	legacyWords.nextMapPolygonVertexIndex_595BC4++
	return C.int(limit)
}

//export nox_xxx_polygonSetAngle_420D40
func nox_xxx_polygonSetAngle_420D40(x, y C.int, index C.uint, remap C.int) *C.uint {
	return (*C.uint)(unsafe.Pointer(SetMapPolygonVertex_420D40(math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), uint32(index), uint32(remap))))
}

//export sub_421010
func sub_421010() *C.char {
	return (*C.char)(clearMapPolygonVertexTable_421010())
}

//export nox_xxx_polygonGetAngle_421030
func nox_xxx_polygonGetAngle_421030(index C.int) *C.char {
	return (*C.char)(unsafe.Pointer(mapPolygonVertexByIndex(uint32(index))))
}

//export sub_421040
func sub_421040(polygon unsafe.Pointer) {
	remapMapPolygonVertices_421040(polygon)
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
	return C.int(findUnusedMapPolygonIndex_421130())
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
	return clearMapPolygonRecords_421430()
}
