package legacy

/*
#include "GAME4_2.h"
#include "GAME4_3.h"
*/
import "C"

import "unsafe"

//export sub_51DD50
func sub_51DD50(x, y, layer, tile C.int) {
	queueMapgenFloodTile_51DD50(int32(x), int32(y), int32(layer), int32(tile))
}

//export sub_51DE30
func sub_51DE30(x, y, layer *C.uint32_t) C.int {
	return C.int(popMapgenFloodTile_51DE30((*uint32)(unsafe.Pointer(x)), (*uint32)(unsafe.Pointer(y)), (*uint32)(unsafe.Pointer(layer))))
}

//export sub_543680
func sub_543680(position *C.float) C.int {
	return C.int(paintMapgenFloorEdge_543680((*mapgenWorldPoint)(unsafe.Pointer(position))))
}

//export sub_5437E0
func sub_5437E0(position *C.int, brush *C.nox_floor_brush_t, step C.int) C.int {
	point := *(*[2]int32)(unsafe.Pointer(position))
	return C.int(floodMapgenFloorEdge_5437E0(point, (*mapgenFloorBrush)(unsafe.Pointer(brush)), int32(step), paintMapgenFloodTile_543BC0))
}

//export sub_543BC0
func sub_543BC0(x, y, layer, tile C.int, brush *C.nox_floor_brush_t, edgeVariation C.int) {
	paintMapgenFloodTile_543BC0(int32(x), int32(y), int32(layer), int32(tile), (*mapgenFloorBrush)(unsafe.Pointer(brush)), int32(edgeVariation))
}

//export nox_xxx_tileSubtile_544310
func nox_xxx_tileSubtile_544310(position *C.float2) C.int {
	return C.int(paintMapgenSubtile_544310((*mapgenWaypointPoint)(unsafe.Pointer(position)), mapgenPlaceTileQuarter))
}
