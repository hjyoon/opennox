package legacy

/*
#include "GAME2_2.h"
*/
import "C"

import (
	"image"
	"unsafe"
)

//export nox_xxx_tileDraw_4815E0
func nox_xxx_tileDraw_4815E0(pos *C.int2, image *nox_video_bag_image_t, tileIndex C.uint16_t) {
	drawTexturedFloorTile_4815E0(floorDrawPoint(pos), floorImagePixels(nil, asImageH(image)))
}

//export sub_481770
func sub_481770(pos *C.int2, image *nox_video_bag_image_t, tileIndex C.uint16_t) {
	tiles := floorTileStorage.Active()
	if int(tileIndex) < len(tiles) {
		drawSolidFloorTile_481770(floorDrawPoint(pos), &tiles[tileIndex])
	}
}

func floorDrawPoint(pos *C.int2) *image.Point {
	if pos == nil {
		return nil
	}
	point := image.Pt(int(pos.field_0), int(pos.field_4))
	return &point
}

//export nox_xxx_drawNoEdges_4818F0
func nox_xxx_drawNoEdges_4818F0(pos *C.int2, edge *C.nox_tile_list_node_t) {}

//export nox_xxx_drawTexEdgesProbably_481900
func nox_xxx_drawTexEdgesProbably_481900(pos *C.int2, edge *C.nox_tile_list_node_t) {
	resources := floorRenderResources{tiles: floorTileStorage.Active()}
	drawTexturedFloorEdge_481900(&resources, floorDrawPoint(pos), (*tileListNativeNode411350)(unsafe.Pointer(edge)))
}

//export sub_476AE0
func sub_476AE0(view *nox_draw_viewport_t, dr *nox_drawable) {
	StampDrawableIntoFloor_476AE0(nil, asDrawable(dr))
}
