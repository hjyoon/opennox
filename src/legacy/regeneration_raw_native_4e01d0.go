package legacy

/*
#include "regeneration_raw_4e01d0.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	regenerationRawEntry4E01D0 = C.nox_xxx_effectRegeneration_4E01D0
	regenerationRawProductABI4E01D0 = regenerationRawABI4E01D0
	regenerationRawDispatchPublic4E01D0 = regenerationRawPublic4E01D0
	regenerationRawTransportLabel4E01D0 = "C"
}

//export nox_xxx_effectRegeneration_4E01D0
func nox_xxx_effectRegeneration_4E01D0(effect unsafe.Pointer, item *C.nox_object_t) {
	regenerationRawNative4E01D0(effect, (*server.Object)(unsafe.Pointer(item)))
}

func RegenerationRawActualDefaultC4E01D0(effect *server.ModifierEff, item *server.Object) bool {
	return RegenerationRawActualDefault4E01D0(effect, item)
}
