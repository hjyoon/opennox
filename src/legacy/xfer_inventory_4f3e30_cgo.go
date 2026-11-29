package legacy

/*
#include "xfer_inventory_4f3e30.h"
*/
import "C"

//export nox_xxx_xfer_4F3E30
func nox_xxx_xfer_4F3E30(version C.uint16_t, owner *C.nox_object_t, count C.int32_t) C.int32_t {
	return C.int32_t(xferInventoryCall4F3E30(
		asObjectS((*nox_object_t)(owner)),
		uint16(version),
		int32(count),
	))
}
