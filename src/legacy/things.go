package legacy

/*
#include "memfile.h"
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME4.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

//export sub_42BFB0
func sub_42BFB0() { Sub_42BFB0() }

//export nox_xxx_objectTOCgetTT_42C2B0
func nox_xxx_objectTOCgetTT_42C2B0(a1 C.ushort) int32 {
	return int32(Nox_xxx_objectTOCgetTT(uint16(a1)))
}

//export sub_42C310
func sub_42C310(a1 C.int, a2 C.ushort) { Sub_42C310(int(a1), uint16(a2)) }

//export sub_42C2E0
func sub_42C2E0(a1_cgo int32) C.ushort { a1 := int(a1_cgo); return C.ushort(Sub_42C2E0(a1)) }

//export sub_42C300
func sub_42C300() C.ushort { return C.ushort(Sub_42C300()) }

//export sub_42BFE0
func sub_42BFE0() { Sub_42BFE0() }

//export sub_4E3AD0
func sub_4E3AD0(ind_cgo int32) int32 { ind := int(ind_cgo); return int32(Sub_4E3AD0(ind)) }

//export nox_xxx_checkFacade_4117E0
func nox_xxx_checkFacade_4117E0(tile *C.nox_tileDef_t) C.int {
	return C.int(thingTileFacade4117E0((*server.TileDef)(unsafe.Pointer(tile))))
}

func Sub_485CF0() {
	nox_free_tile_defs()
}
func Sub_485F30() {
	sub_485F30()
}

func Nox_thing_read_floor_485B30(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return readFloorTileImages(f, buf[:256])
}

func Nox_thing_read_edge_485D40(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return readFloorEdgeImages(f, buf[:256])
}
