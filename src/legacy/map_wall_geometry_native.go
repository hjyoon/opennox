package legacy

/*
#include "GAME1_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_wallMath_427F30
func nox_xxx_wallMath_427F30(pos *C.int2, region *C.int) C.int {
	return C.int(bool2int(mapWallRegionContains_427F30(int32(pos.field_0), int32(pos.field_4), (*[8]int32)(unsafe.Pointer(region)))))
}

//export sub_428170
func sub_428170(region unsafe.Pointer, bounds *C.int4) C.int {
	*(*[4]int32)(unsafe.Pointer(bounds)) = mapWallRegionBounds_428170((*[8]int32)(region))
	return 0
}
