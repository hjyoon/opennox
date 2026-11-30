package legacy

/*
#include "defs.h"
void nox_xxx_effectRegenerationNative_4E01D0(void* effect, nox_object_t* item, void* context);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	registerRegenerationEffect4E01D0(C.nox_xxx_effectRegenerationNative_4E01D0)
}

//export nox_xxx_effectRegenerationNative_4E01D0
func nox_xxx_effectRegenerationNative_4E01D0(effect unsafe.Pointer, item *C.nox_object_t, _ unsafe.Pointer) {
	regenerationEffectCall4E01D0((*server.ModifierEff)(effect), asObjectS((*nox_object_t)(item)))
}
