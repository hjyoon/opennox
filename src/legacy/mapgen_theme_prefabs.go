package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_520CE0
func sub_520CE0(raw *C.uint8_t, file *C.FILE) *C.char {
	theme := (*mapgenPrefabTheme)(unsafe.Pointer(raw))
	return (*C.char)(unsafe.Pointer(legacyMapgenThemeReader(unsafe.Pointer(file)).readPrefabEntry_520CE0(theme)))
}

//export nox_xxx_genReadPrefab_520BF0
func nox_xxx_genReadPrefab_520BF0(raw *C.uint8_t, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readPrefabs((*mapgenPrefabTheme)(unsafe.Pointer(raw)))
}
