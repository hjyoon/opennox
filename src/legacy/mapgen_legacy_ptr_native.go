package legacy

/*
#include "mapgen_legacy_ptr.h"
*/
import "C"

import "unsafe"

//export nox_mapgenLegacyPtrRegister
func nox_mapgenLegacyPtrRegister(ptr unsafe.Pointer) C.uint32_t {
	return C.uint32_t(registerMapgenPointer(ptr))
}

//export nox_mapgenLegacyPtrResolve
func nox_mapgenLegacyPtrResolve(value C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(mapgenPointers.resolve(uintptr(value)))
}

//export nox_mapgenLegacyPtrForget
func nox_mapgenLegacyPtrForget(ptr unsafe.Pointer) {
	forgetMapgenPointer(ptr)
}
