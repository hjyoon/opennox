package legacy

/*
#include "trap_drop_4ed580.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_xxx_dropTrap_4ED580
func nox_xxx_dropTrap_4ED580(
	owner, trap *C.nox_object_t,
	point *C.float2,
) C.int {
	return C.int(trapDropCall4ED580(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(trap)),
		(*types.Pointf)(unsafe.Pointer(point)),
	))
}
