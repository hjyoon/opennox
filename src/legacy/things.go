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

	"github.com/opennox/opennox/v1/server"
)

//export sub_42BFB0
func sub_42BFB0() { ResetMapObjectTypeTOC_42BFB0() }

//export nox_xxx_objectTOCgetTT_42C2B0
func nox_xxx_objectTOCgetTT_42C2B0(a1 C.ushort) int32 {
	return int32(MapObjectTypeIndexForCode_42C2B0(uint16(a1)))
}

//export sub_42C310
func sub_42C310(a1 C.int, a2 C.ushort) { SetMapObjectTypeCode_42C310(int(a1), uint16(a2)) }

//export sub_42C2E0
func sub_42C2E0(a1_cgo int32) C.ushort {
	a1 := int(a1_cgo)
	return C.ushort(MapObjectTypeCode_42C2E0(a1))
}

//export sub_42C300
func sub_42C300() C.ushort { return C.ushort(MapObjectTypeCodeCount_42C300()) }

//export sub_42BFE0
func sub_42BFE0() { BuildMapObjectTypeTOC_42BFE0() }

//export sub_4E3AD0
func sub_4E3AD0(ind_cgo int32) int32 {
	ind := int(ind_cgo)
	return int32(ObjectTypeNeedsServerInstance_4E3AD0(ind))
}

//export nox_xxx_checkFacade_4117E0
func nox_xxx_checkFacade_4117E0(tile *C.nox_tileDef_t) C.int {
	return C.int(thingTileFacade4117E0((*server.TileDef)(unsafe.Pointer(tile))))
}
