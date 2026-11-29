package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME4.h"
*/
import "C"

import "unsafe"

//export nox_xxx_checkInversionEffect_4FA4F0
func nox_xxx_checkInversionEffect_4FA4F0(root, target *C.nox_object_t) C.int32_t {
	return C.int32_t(inversionInventoryCore4FA4F0(unsafe.Pointer(root), unsafe.Pointer(target)))
}
