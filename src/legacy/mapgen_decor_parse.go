package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_genReadDecor_51F9F0
func nox_xxx_genReadDecor_51F9F0(raw *C.uint32_t, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readDecor((*mapgenDecorTheme)(unsafe.Pointer(raw)))
}
