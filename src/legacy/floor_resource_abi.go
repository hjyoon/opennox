package legacy

/*
#include "GAME2_2.h"
#include "floor_tile_storage.h"

*/
import "C"

import (
	"github.com/opennox/opennox/v1/internal/binfile"
	"unsafe"
)

//export nox_thing_read_floor_485B30
func nox_thing_read_floor_485B30(file *nox_memfile, scratch *C.char) C.int {
	return C.int(readFloorTileImages_485B30((*binfile.MemFile)(unsafe.Pointer(file)), unsafe.Slice((*byte)(unsafe.Pointer(scratch)), 256)))
}

//export nox_thing_read_edge_485D40
func nox_thing_read_edge_485D40(file *nox_memfile, scratch *C.char) C.int {
	return C.int(readFloorEdgeImages_485D40((*binfile.MemFile)(unsafe.Pointer(file)), unsafe.Slice((*byte)(unsafe.Pointer(scratch)), 256)))
}

//export nox_xxx_tile_486060
func nox_xxx_tile_486060() C.int {
	return C.int(invalidateFloorBuffer_486060())
}
