package legacy

/*
#include <stdlib.h>
#include "GAME1_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

*/
import "C"

import (
	"unsafe"
)

func mapgenFloorCell(x, y int32) *C.obj_5D4594_2650668_t {
	return (*C.obj_5D4594_2650668_t)(unsafe.Pointer(mapgenFloorCellForWorld(nil, x, y)))
}

//export sub_51DA70
func sub_51DA70(x, y, brushToken, layer, merge C.int) C.int {
	brush := (*C.nox_floor_brush_t)(resolveMapgenPointer(uintptr(uint32(brushToken))))
	return nox_floorBrushApplyNative_51DA70(x, y, brush, layer, merge)
}

//export nox_xxx_tileListAddNewSubtile_422160
func nox_xxx_tileListAddNewSubtile_422160(tile, variation, edge, edgeVariation C.int) *C.nox_tile_list_node_t {
	fields := floorTileFields{TileIndex: int32(tile), TileVariant: int32(variation), EdgeIndex: int32(edge), EdgeVariant: int32(edgeVariation)}
	node := newFloorSubtileInWorld(nil, fields)
	return (*C.nox_tile_list_node_t)(unsafe.Pointer(node))
}

//export nox_xxx_tileFreeTileOne_4221E0
func nox_xxx_tileFreeTileOne_4221E0(ptr unsafe.Pointer) *C.nox_tile_list_node_t {
	return (*C.nox_tile_list_node_t)(unsafe.Pointer(freeFloorSubtile((*tileListNativeNode411350)(ptr))))
}

//export nox_xxx_mapSwitchLevel_4D12E0_tileFree
func nox_xxx_mapSwitchLevel_4D12E0_tileFree() {
	ResetMapFloorTiles_4D14DD()
}

//export nox_xxx_tileFreeTile_422200
func nox_xxx_tileFreeTile_422200(head **C.nox_tile_list_node_t) {
	freeFloorSubtiles((**tileListNativeNode411350)(unsafe.Pointer(head)))
}

func allocateFloorSubtileBatch(count uintptr) *tileListNativeNode411350 {
	return (*tileListNativeNode411350)(C.calloc(C.size_t(count), C.sizeof_nox_tile_list_node_t))
}

//export nox_floorBrushApplyNative_51DA70
func nox_floorBrushApplyNative_51DA70(x, y C.int, brush *C.nox_floor_brush_t, layer, merge C.int) C.int {
	return C.int(legacyMapgenFloorEditor(nil).applyBrush_51DA70(int32(x), int32(y), (*mapgenFloorBrush)(unsafe.Pointer(brush)), int32(layer), int32(merge)))
}

//export nox_xxx_tile_543C50
func nox_xxx_tile_543C50(baseTile C.uint32_t, head **C.nox_tile_list_node_t, tile, variation, edge, edgeVariation, merge C.int) C.int {
	paint := mapgenFloorSubtilePaint{tileIndex: int32(tile), tileVariant: int32(variation), edgeIndex: int32(edge), edgeVariant: int32(edgeVariation)}
	return C.int(editMapgenFloorSubtiles_543C50(int32(baseTile), (**tileListNativeNode411350)(unsafe.Pointer(head)), paint, merge != 0, nil))
}

//export sub_543E60
func sub_543E60(node *C.nox_tile_list_node_t, selector C.int) C.int {
	return C.int(bool2int(mergeMapgenFloorSubtileEdge_543E60((*tileListNativeNode411350)(unsafe.Pointer(node)), int32(selector))))
}

//export nox_xxx_mapGenEdge_543EB0
func nox_xxx_mapGenEdge_543EB0(edgeIndex, selector C.int) C.int {
	return C.int(resolveMapgenFloorEdgeVariant_543EB0(int32(edgeIndex), int32(selector)))
}
