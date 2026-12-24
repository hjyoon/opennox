package legacy

/*
#include "GAME4_2.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

//export nox_xxx_genDecorReadCopy_520660
func nox_xxx_genDecorReadCopy_520660(raw *C.uint32_t, definition *C.nox_cgo_const_char, file *C.FILE) C.int {
	record := resolveMapgenPointer(uintptr(unsafe.Pointer(definition)))
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readDecorCopy((*mapgenDecorTheme)(unsafe.Pointer(raw)), (*C.nox_mapgen_decor_definition_legacy)(record))
}
