package cfixture

/*
#include "GAME4_3.h"

_Static_assert(sizeof(int2) == 8, "map trace grid is two 32-bit words");
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

func MapTraceRay535250(from, to types.Pointf, flags byte, point *types.Pointf, grid *[2]int32) bool {
	line := C.float4{
		field_0: C.float(from.X), field_4: C.float(from.Y),
		field_8: C.float(to.X), field_C: C.float(to.Y),
	}
	return C.nox_xxx_mapTraceRay_535250(&line, (*C.float2)(unsafe.Pointer(point)), (*C.int2)(unsafe.Pointer(grid)), C.char(flags)) != 0
}
