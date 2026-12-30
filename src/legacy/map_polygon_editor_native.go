package legacy

/*
#include "GAME1_1.h"
#include "GAME2_1.h"

*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	polygonDraftVerticesOffset_656EB8 = 534820 // GAME.EXE 00420E35 appends a draft vertex index.
	polygonDraftCapacity              = (mapPolygonVertexTableOffset_6572B8 - polygonDraftVerticesOffset_656EB8) / 4
)

//export sub_420E80
func sub_420E80(x, y, limit C.float) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(NearestMapPolygonVertex_420E80(float32(x), float32(y), float32(limit))))
}

//export sub_420DA0
func sub_420DA0(x, y C.float) *C.uint {
	count := memmap.PtrUint16(0x5D4594, polygonDraftVertexCountOffset_663EBC)
	if *count >= polygonDraftCapacity {
		return nil
	}
	if noxflags.HasGame(noxflags.GameMapEditor) {
		if existing := sub_420E80(x, y, 900); existing != nil {
			if sub_421B40(existing) == 0 {
				*memmap.PtrUint32(0x5D4594, polygonDraftVerticesOffset_656EB8+4*uintptr(*count)) = uint32(*existing)
				*count++
			}
			return nil
		}
		point := [2]int32{server.X87TruncateSignedDWORD419A70(float32(x)), server.X87TruncateSignedDWORD419A70(float32(y))}
		if findMapPolygonAt(&point, 0, false) != nil {
			return nil
		}
	}
	index := sub_420D10()
	if index >= mapPolygonVertexCapacity {
		legacyWords.nextMapPolygonVertexIndex_595BC4 = C.uint32_t(index)
		return nil
	}
	bitsX := C.int(int32(math.Float32bits(float32(x))))
	bitsY := C.int(int32(math.Float32bits(float32(y))))
	angle := nox_xxx_polygonSetAngle_420D40(bitsX, bitsY, C.uint(index), 0)
	*memmap.PtrUint32(0x5D4594, polygonDraftVerticesOffset_656EB8+4*uintptr(*count)) = uint32(*angle)
	*count++
	return angle
}

//export sub_421160
func sub_421160(raw unsafe.Pointer) C.int {
	resetMapPolygonFields_421160((*mapPolygonRecord)(raw))
	return 0
}

//export sub_4211D0
func sub_4211D0(raw unsafe.Pointer) C.int {
	polygon := (*mapPolygonRecord)(raw)
	name := memmap.PtrT[[100]byte](0x587000, polygonEditorNameOffset_595BCC)
	alloc.StrCopy(name[:], alloc.GoStringS(polygon.Name[:]))
	*memmap.PtrT[[3]byte](0x587000, polygonEditorColorOffset_595C30) = polygon.Color
	*memmap.PtrUint8(0x587000, polygonEditorZoneOffset_595C4A) = polygon.AudioZone
	polygon.Flags, polygon.VisitedPlayers = 0, 0
	return 0
}

//export sub_421230
func sub_421230() *C.uchar {
	return (*C.uchar)(unsafe.Pointer(newMapPolygon_421230()))
}

//export sub_4214D0
func sub_4214D0() {
	count := memmap.PtrUint16(0x5D4594, polygonDraftVertexCountOffset_663EBC)
	if *count < 3 || *count > polygonDraftCapacity {
		return
	}
	vertices := memmap.PtrT[[polygonDraftCapacity]uint32](0x5D4594, polygonDraftVerticesOffset_656EB8)
	bounds, err := (mapPolygonTable{}).bounds(vertices[:*count])
	if err != nil {
		return
	}
	data, release := alloc.Calloc(int(*count), 4)
	if data == nil {
		return
	}
	raw := unsafe.Pointer(sub_421230())
	if raw == nil {
		release()
		return
	}
	nox_xxx_polygonSetVertexIndicesNative(raw, (*C.uint32_t)(data))
	copy(unsafe.Slice((*uint32)(data), *count), vertices[:*count])
	polygon := (*mapPolygonRecord)(raw)
	polygon.VertexCount, polygon.Bounds = *count, bounds
	*count = 0
}

//export nox_xxx_polygonDrawColor_421B80
func nox_xxx_polygonDrawColor_421B80() { UpdateCameraPolygonLightingAndAudio_421B80() }
