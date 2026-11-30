package legacy

/*
#include "defs.h"
void nox_xxx_attribContinualReplen_4E02C0(void* effect, nox_object_t* item, void* context);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func continualReplenishmentEffectPointer4E02C0() unsafe.Pointer {
	return C.nox_xxx_attribContinualReplen_4E02C0
}

//export nox_xxx_attribContinualReplen_4E02C0
func nox_xxx_attribContinualReplen_4E02C0(effect unsafe.Pointer, item *C.nox_object_t, _ unsafe.Pointer) {
	continualReplenishmentEffectCall4E02C0((*server.ModifierEff)(effect), asObjectS((*nox_object_t)(item)))
}
