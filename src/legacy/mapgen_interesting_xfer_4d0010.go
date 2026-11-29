package legacy

/*
#include <stdint.h>
#include "GAME1_1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_interesting_xfer_4D0010
func nox_xxx_interesting_xfer_4D0010(origin *C.uint32_t, nextExtent C.int) C.int {
	return C.int(interestingXferNative4D0010(
		(*[2]uint32)(unsafe.Pointer(origin)),
		int32(nextExtent),
		interestingXferRuntimeDeps4D0010(),
	))
}
