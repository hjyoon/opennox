package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenChoiceNextNative_520380
func nox_mapgenChoiceNextNative_520380(ref C.uintptr_t) *C.uint32_t {
	choice := mapgenResolveDecorChoice(ref)
	if choice == nil {
		return nil
	}
	return (*C.uint32_t)(unsafe.Pointer(mapgenResolveDecorChoice(C.uintptr_t(choice.next))))
}

//export sub_520D50
func sub_520D50(raw *C.uint32_t) *C.uint32_t {
	mapgenFreeTheme_520D50((*mapgenThemeRecord)(unsafe.Pointer(raw)))
	return nil
}
