package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export nox_xxx_mapgenAllocBuffer_5213E0
func nox_xxx_mapgenAllocBuffer_5213E0() C.int { return C.int(bool2int(allocateMapgenBuffer())) }

//export nox_xxx_mapgenFreeBuffer_521400
func nox_xxx_mapgenFreeBuffer_521400() { freeMapgenBuffer() }

//export nox_mapgenPrepareWorkspaceNative
func nox_mapgenPrepareWorkspaceNative(theme *C.uint8_t) C.int {
	return C.int(bool2int(legacyMapgenLayout.prepareWorkspace((*mapgenThemeAlgorithm)(unsafe.Pointer(theme)))))
}
