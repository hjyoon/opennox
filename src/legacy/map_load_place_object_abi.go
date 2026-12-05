package legacy

/*
#include "map_load_place_object_4f3f50.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"unsafe"
)

//export nox_xxx_servMapLoadPlaceObj_4F3F50
func nox_xxx_servMapLoadPlaceObj_4F3F50(
	object, owner *C.nox_object_t,
	placementOrigin *C.nox_map_translation_4F3F50,
) C.int32_t {
	return C.int32_t(placeLoadedMapObjectRuntime_4F3F50(
		asObjectS((*nox_object_t)(object)),
		asObjectS((*nox_object_t)(owner)),
		(*ntype.Point32)(unsafe.Pointer(placementOrigin)),
	))
}
