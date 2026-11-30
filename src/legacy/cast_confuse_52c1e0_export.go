package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_castConfuse_52C1E0
func nox_xxx_castConfuse_52C1E0(spellID C.int, second unsafe.Pointer, caster *C.nox_object_t, fourth *C.nox_object_t, arg unsafe.Pointer, power C.int) C.int {
	return C.int(castConfuseCall52C1E0(
		asObjectS((*nox_object_t)(caster)),
		(*server.SpellAcceptArg)(arg),
		int32(power),
	))
}
