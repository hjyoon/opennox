package legacy

/*
#include "cgo_const.h"
#include <stdint.h>
#include "GAME4.h"
#include "GAME3_2.h"
#include "GAME1_2.h"
typedef const float2 nox_const_float2;

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

//export nox_mapgenClearPendingScriptIDs_503B30
func nox_mapgenClearPendingScriptIDs_503B30(first *C.nox_object_t) {
	clearMapgenPendingScriptIDs_503B30(asObjectS(first))
}

//export sub_4D3C80
func sub_4D3C80(words *C.uint32_t) *C.uint32_t {
	orderMapRegionCorners_4D3C80((*ntype.MapRegionCorners)(unsafe.Pointer(words)))
	return words
}

//export nox_mapgenBuildPlaceBounds_503B30
func nox_mapgenBuildPlaceBounds_503B30(at, fixedAt *C.nox_const_float2, recordRaw *C.nox_cgo_const_void, cornerBuffer *C.int32_t, bounds *C.int4) {
	rectangle := buildMapgenPlaceBounds_503B8A(
		(*mapgenWorldPoint)(unsafe.Pointer(at)), (*mapgenWorldPoint)(unsafe.Pointer(fixedAt)),
		(*mapgenArchiveRecord)(unsafe.Pointer(recordRaw)), (*ntype.MapRegionCorners)(unsafe.Pointer(cornerBuffer)),
	)
	// The caller may use overlapping corner and rectangle buffers.
	*(*ntype.MapRegionBounds)(unsafe.Pointer(bounds)) = rectangle
}

//export nox_mapgenPlaceOffset_503B30
func nox_mapgenPlaceOffset_503B30(coordinate C.float, origin C.int32_t) C.int32_t {
	return C.int32_t(mapgenPlaceOffset_503CEC(float32(coordinate), int32(origin)))
}

//export nox_mapgenWallSpan_503B30
func nox_mapgenWallSpan_503B30(count C.uint32_t) C.float {
	return C.float(mapgenWallSpan_503CB4(uint32(count)))
}

//export nox_mapgenFixCoordsNative_503B30
func nox_mapgenFixCoordsNative_503B30(x, y C.float, fixedX, fixedY *C.float) C.int {
	at := C.float2{field_0: x, field_4: y}
	var fixed C.float2
	if !mapgenFixWorldCoords_4D3D90((*mapgenWorldPoint)(unsafe.Pointer(&at)), (*mapgenWorldPoint)(unsafe.Pointer(&fixed))) {
		return 0
	}
	*fixedX = fixed.field_0
	*fixedY = fixed.field_4
	return 1
}

//export nox_mapgenPlaceGeometryNative_503B30
func nox_mapgenPlaceGeometryNative_503B30(x, y, fixedX, fixedY C.float, record *C.nox_cgo_const_void, originX, originY C.int32_t, bounds, delta *C.int32_t) C.int {
	if record == nil || bounds == nil || delta == nil {
		return 0
	}
	at := C.float2{field_0: x, field_4: y}
	fixed := C.float2{field_0: fixedX, field_4: fixedY}
	var corners [8]C.int32_t
	var rectangle C.int4
	nox_mapgenBuildPlaceBounds_503B30(&at, &fixed, record, &corners[0], &rectangle)
	// Match memcpy before the delta stores, including overlapping outputs.
	copy(unsafe.Slice((*byte)(unsafe.Pointer(bounds)), 16), unsafe.Slice((*byte)(unsafe.Pointer(&rectangle)), 16))
	out := unsafe.Slice(delta, 2)
	out[0] = nox_mapgenPlaceOffset_503B30(fixedX, originX)
	out[1] = nox_mapgenPlaceOffset_503B30(fixedY, originY)
	return 1
}

//export sub_503B30
func sub_503B30(at *C.float2) C.int {
	if at == nil {
		return 0
	}
	return C.int(bool2int(mapgenPlaceEntry503B30(float32(at.field_0), float32(at.field_4))))
}

//export sub_503EC0
func sub_503EC0(object *C.nox_object_t, out *C.float2) C.int {
	return C.int(bool2int(positionMapgenStagedObject503EC0(asObjectS(object), (*mapgenWorldPoint)(unsafe.Pointer(out)))))
}
