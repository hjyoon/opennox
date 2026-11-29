package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_520CE0
func sub_520CE0(raw *C.uint8_t, file *C.FILE) *C.char {
	theme := (*[mapgenThemeWordCount]C.uint32_t)(unsafe.Pointer(raw))
	return (*C.char)(unsafe.Pointer(mapgenReadThemePrefabEntry(theme, unsafe.Pointer(file))))
}

//export nox_xxx_genReadPrefab_520BF0
func nox_xxx_genReadPrefab_520BF0(raw *C.uint8_t, file *C.FILE) C.int {
	return mapgenReadThemePrefab((*mapgenDecorByte)(unsafe.Pointer(raw)), unsafe.Pointer(file))
}
