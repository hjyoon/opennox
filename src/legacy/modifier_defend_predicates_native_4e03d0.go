package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_inversionEffect_4E03D0
func nox_xxx_inversionEffect_4E03D0(effect unsafe.Pointer, item *C.nox_object_t, context C.uintptr_t, target *C.nox_object_t, other C.uintptr_t, output *C.int32_t) C.int32_t {
	return C.int32_t(modifierPredicateNative4E03D0(effect, (*int32)(unsafe.Pointer(output)), true))
}

//export nox_xxx_gripEffect_4E0480
func nox_xxx_gripEffect_4E0480(effect unsafe.Pointer, item *C.nox_object_t, context C.uintptr_t, target *C.nox_object_t, other C.uintptr_t, output *C.int32_t) C.int32_t {
	return C.int32_t(modifierPredicateNative4E03D0(effect, (*int32)(unsafe.Pointer(output)), false))
}

//export nox_xxx_unusedCheckGripEffect_4E03F0
func nox_xxx_unusedCheckGripEffect_4E03F0(first, second C.uintptr_t, item *C.nox_object_t, context C.uintptr_t) C.int32_t {
	return C.int32_t(modifierGripScanNative4E03F0(uintptr(first), uintptr(second), unsafe.Pointer(item), uintptr(context)))
}
