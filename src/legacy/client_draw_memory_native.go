package legacy

/*
#include "defs.h"
#include "client__draw__parse__parse.h"
*/
import "C"

import "unsafe"

//export nox_xxx_draw_44C650_free_kind
func nox_xxx_draw_44C650_free_kind(pointer unsafe.Pointer, kind C.int) {
	Nox_xxx_draw_44C650_free_kind(pointer, int(kind))
}

//export nox_free_tile_defs
func nox_free_tile_defs() C.int {
	freeFloorTileImages()
	return 1
}

//export sub_485F30
func sub_485F30() C.int {
	freeFloorEdgeImages()
	return 1
}
