package legacy

/*
#include "GAME2_2.h"
*/
import "C"

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

//export sub_476D70
func sub_476D70(dst *C.uint32_t, src *C.int, size C.uint) C.short {
	var last uint16
	offset := 0
	for range size >> 2 {
		from := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(src), offset)), 4)
		to := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(dst), offset)), 4)
		word := binary.LittleEndian.Uint32(from)
		binary.LittleEndian.PutUint32(to, word)
		last = uint16(word)
		offset += 4
	}
	if size&3 != 0 {
		from := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(src), offset)), 2)
		to := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(dst), offset)), 2)
		last = binary.LittleEndian.Uint16(from)
		binary.LittleEndian.PutUint16(to, last)
	}
	return C.short(last)
}

var floorDrawIDs = floorDrawIdentities{
	texturedTile: C.nox_xxx_tileDraw_4815E0,
	texturedEdge: C.nox_xxx_drawTexEdgesProbably_481900,
	solidTile:    C.sub_481770,
	noEdge:       C.nox_xxx_drawNoEdges_4818F0,
}

func nativeFloorDrawPoint(point *image.Point) *C.int2 {
	if point == nil {
		return nil
	}
	return &C.int2{field_0: C.int(point.X), field_4: C.int(point.Y)}
}

func init() {
	floorForeignTileDraw = func(addr unsafe.Pointer, pos *image.Point, handle noxrender.ImageHandle, index uint16) {
		point := nativeFloorDrawPoint(pos)
		callFloorTileDraw(addr, point, (*nox_video_bag_image_t)(handle), C.uint16_t(index))
		if pos != nil {
			*pos = *floorDrawPoint(point)
		}
	}
	floorForeignEdgeDraw = func(addr unsafe.Pointer, pos *image.Point, edge *tileListNativeNode411350) {
		point := nativeFloorDrawPoint(pos)
		callFloorEdgeDraw(addr, point, (*C.nox_tile_list_node_t)(unsafe.Pointer(edge)))
		if pos != nil {
			*pos = *floorDrawPoint(point)
		}
	}
}

//export nox_xxx_tileCallDrawEdges_481BF0
func nox_xxx_tileCallDrawEdges_481BF0(pos *C.int2, edges *C.nox_tile_list_node_t) {
	for edge := edges; edge != nil; edge = edge.next {
		switch fn := floorEdgeDraw_5ACD40; fn {
		case nil, NoFloorEdgeDrawAddress_481BE0():
			return
		case TexturedFloorEdgeDrawAddress_481900():
			nox_xxx_drawTexEdgesProbably_481900(pos, edge)
		default:
			callFloorEdgeDraw(fn, pos, edge)
		}
	}
}

//export nox_xxx_tileCheckRedrawMB_482570
func nox_xxx_tileCheckRedrawMB_482570(vp *nox_draw_viewport_t) C.int {
	return C.int(VisibleFloorRequiresTextures_482570(asViewport(vp)))
}

//export nox_xxx_tileDrawImpl_4826A0
func nox_xxx_tileDrawImpl_4826A0(vp *nox_draw_viewport_t) C.int {
	RedrawFloorBuffer_4826A0(asViewport(vp))
	return 0
}

//export nox_xxx_tileDrawMB_481C20_A
func nox_xxx_tileDrawMB_481C20_A(vp *nox_draw_viewport_t, world C.int) {
	Nox_xxx_tileDrawMB_481C20_A(asViewport(vp), int(world))
}

//export nox_xxx_tileDrawMB_481C20_B
func nox_xxx_tileDrawMB_481C20_B(vp *nox_draw_viewport_t, world C.int) {
	Nox_xxx_tileDrawMB_481C20_B(asViewport(vp), int(world))
}
