package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_script_511C50
func nox_xxx_script_511C50(scriptID C.int) *C.nox_object_t {
	if entry := scriptObjectCacheForActiveServer().findScriptObjectCacheEntry_511C50(int32(scriptID), true); entry != nil {
		return (*C.nox_object_t)(entry.nativeObject)
	}
	return nil
}

//export nox_xxx_scriptPrepareFoundUnit_511D70
func nox_xxx_scriptPrepareFoundUnit_511D70(foundObject *C.nox_object_t) C.intptr_t {
	entry := scriptObjectCacheForActiveServer().rememberScriptObject_511D70(asObjectS(foundObject), unsafe.Pointer(foundObject))
	return C.intptr_t(uintptr(unsafe.Pointer(entry)))
}

//export sub_511DE0
func sub_511DE0(departingObject *C.nox_object_t) C.intptr_t {
	return C.intptr_t(scriptObjectCacheForActiveServer().forgetCachedScriptObject_511DE0(asObjectS(departingObject)))
}

//export sub_511E20
func sub_511E20() C.intptr_t {
	return C.intptr_t(scriptObjectCacheForActiveServer().clearScriptObjectCache_511E20())
}
