package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_script_511C50
func nox_xxx_script_511C50(id C.int) *C.nox_object_t {
	if node := findScriptObjectCacheNode(int32(id), true); node != nil {
		return (*C.nox_object_t)(node.object)
	}
	return nil
}

//export nox_xxx_scriptPrepareFoundUnit_511D70
func nox_xxx_scriptPrepareFoundUnit_511D70(object *C.nox_object_t) C.intptr_t {
	node := rememberScriptObject(asObjectS(object), unsafe.Pointer(object))
	return C.intptr_t(uintptr(unsafe.Pointer(node)))
}

//export sub_511DE0
func sub_511DE0(object *C.nox_object_t) C.intptr_t {
	return C.intptr_t(forgetCachedScriptObject(asObjectS(object)))
}

//export sub_511E20
func sub_511E20() C.intptr_t {
	return C.intptr_t(clearScriptObjectCache())
}
