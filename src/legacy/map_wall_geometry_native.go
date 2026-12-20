package legacy

/*
#include "GAME1_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

//export nox_xxx_wallMath_427F30
func nox_xxx_wallMath_427F30(pos *C.int2, region *C.int) C.int {
	return C.int(bool2int(mapWallRegionContains_427F30(int32(pos.field_0), int32(pos.field_4), (*ntype.MapRegionCorners)(unsafe.Pointer(region)))))
}

//export sub_428170
func sub_428170(region unsafe.Pointer, bounds *C.int4) C.int {
	MapRegionBounds_428170(region, unsafe.Pointer(bounds))
	return 0
}
