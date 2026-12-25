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

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

//export sub_42BFB0
func sub_42BFB0() { ResetMapObjectTypeTOC_42BFB0() }

//export nox_xxx_objectTOCgetTT_42C2B0
func nox_xxx_objectTOCgetTT_42C2B0(typeCode C.ushort) int32 {
	return int32(MapObjectTypeIndexOnFile_42C2B0(cryptfile.Global(), uint16(typeCode)))
}

//export sub_42C310
func sub_42C310(typeIndex C.int, typeCode C.ushort) {
	SetMapObjectTypeCode_42C310(int(typeIndex), uint16(typeCode))
}

//export sub_42C2E0
func sub_42C2E0(typeIndex int32) C.ushort {
	return C.ushort(MapObjectTypeCode_42C2E0(int(typeIndex)))
}

//export sub_42C300
func sub_42C300() C.ushort { return C.ushort(MapObjectTypeCodeCount_42C300()) }

//export sub_42BFE0
func sub_42BFE0() { BuildMapObjectTypeTOC_42BFE0(nil) }

//export sub_4E3AD0
func sub_4E3AD0(ind_cgo int32) int32 {
	ind := int(ind_cgo)
	return int32(ObjectTypeNeedsServerInstance_4E3AD0(ind))
}

//export nox_xxx_checkFacade_4117E0
func nox_xxx_checkFacade_4117E0(tile *C.nox_tileDef_t) C.int {
	return C.int(floorNeedsTexture_4117E0((*server.TileDef)(unsafe.Pointer(tile))))
}
