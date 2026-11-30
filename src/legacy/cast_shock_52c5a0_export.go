package legacy

/*
#include "cast_shock_52c5a0.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_useShock_52C5A0
func nox_xxx_useShock_52C5A0(spellID C.int, second unsafe.Pointer, caster, context *C.nox_object_t, arg unsafe.Pointer, power C.int) C.int {
	return C.int(castShockCall52C5A0(
		asObjectS((*nox_object_t)(caster)),
		asObjectS((*nox_object_t)(context)),
		(*server.SpellAcceptArg)(arg),
		int32(power),
	))
}
