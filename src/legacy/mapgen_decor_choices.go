package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_gen_520380
func nox_xxx_gen_520380(file *C.FILE) *C.uint32_t {
	head := mapgenReadChoices(unsafe.Pointer(file))
	return (*C.uint32_t)(unsafe.Pointer(mapgenResolveDecorChoice(C.uintptr_t(head))))
}

//export nox_xxx_gen_5205B0
func nox_xxx_gen_5205B0(file *C.FILE) *C.uint32_t {
	entry, _ := mapgenReadForeach(unsafe.Pointer(file))
	return (*C.uint32_t)(unsafe.Pointer(entry))
}
