package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_xxx_findObjectAtCursor_54AF40
func nox_xxx_findObjectAtCursor_54AF40(raw *nox_object_t) *nox_object_t {
	return asObjectC(Nox_xxx_findObjectAtCursor_54AF40(asObjectS(raw)))
}

//export nox_xxx_playerCursorScanFn_54AFB0
func nox_xxx_playerCursorScanFn_54AFB0(raw *nox_object_t, cursor *C.float2) {
	considerServerCursorObject_54AFB0(asObjectS(raw), (*types.Pointf)(unsafe.Pointer(cursor)))
}
