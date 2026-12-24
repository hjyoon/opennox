package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_522300
func sub_522300(holder, item *C.nox_object_t) *C.nox_object_t {
	return asObjectC(mapGenAttachInventory522300(asObjectS(holder), asObjectS(item)))
}

//export nox_xxx_mapgen_521FE0
func nox_xxx_mapgen_521FE0(theme *C.uint8_t, holder *C.nox_object_t, choices C.uintptr_t) {
	applyMapgenInventoryChoice((*mapgenThemeRecord)(unsafe.Pointer(theme)), asObjectS(holder), uintptr(choices))
}

//export nox_mapgenFindForeachChoicesNative_521C60
func nox_mapgenFindForeachChoicesNative_521C60(foreachRef C.uintptr_t, typeID C.uint16_t) *C.uint32_t {
	entry := mapGenFindForeach521C60(uintptr(foreachRef), uint16(typeID), mapGenForeachLookup)
	if entry == nil {
		return nil
	}
	return (*C.uint32_t)(resolveMapgenPointer(uintptr(entry.choiceToken)))
}

//export nox_mapgenApplyForeachNative_521C60
func nox_mapgenApplyForeachNative_521C60(theme *C.uint8_t, foreachRef C.uintptr_t) {
	nox_xxx_mapgen_521C60(theme, foreachRef)
}

//export nox_xxx_mapgen_521C60
func nox_xxx_mapgen_521C60(theme *C.uint8_t, foreachRef C.uintptr_t) C.int {
	applyMapgenPrefabChoices((*mapgenThemeRecord)(unsafe.Pointer(theme)), uintptr(foreachRef), nil)
	return 0
}
