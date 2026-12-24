package legacy

/*
#include "GAME4_2.h"
#include "cgo_const.h"
#include "mapgen_theme_native.h"
*/
import "C"

import "unsafe"

func mapgenThemeByToken(token C.int) *C.uint8_t {
	return (*C.uint8_t)(resolveMapgenPointer(uintptr(uint32(token))))
}

//export nox_xxx_genReadAlgData_51EBB0
func nox_xxx_genReadAlgData_51EBB0(token C.int, file *C.FILE) C.int {
	return nox_mapgenReadAlgDataNative_51EBB0(mapgenThemeByToken(token), file)
}

//export nox_mapgenReadAlgDataNative_51EBB0
func nox_mapgenReadAlgDataNative_51EBB0(raw *C.uint8_t, file *C.FILE) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readAlgorithm((*mapgenThemeAlgorithm)(unsafe.Pointer(raw))))
}

//export nox_mapgenReadSpellSetNative_51EFB0
func nox_mapgenReadSpellSetNative_51EFB0(raw *C.uint8_t, file *C.FILE) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readSpellSet((*mapgenThemeRecord)(unsafe.Pointer(raw))))
}

//export nox_xxx_genReadSpellSet_51EFB0
func nox_xxx_genReadSpellSet_51EFB0(token C.int, file *C.FILE) C.int {
	return nox_mapgenReadSpellSetNative_51EFB0(mapgenThemeByToken(token), file)
}

//export nox_mapgenReadExitNative_51F800
func nox_mapgenReadExitNative_51F800(raw *C.uint8_t, file *C.FILE) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readExit((*mapgenExitTheme)(unsafe.Pointer(raw))))
}

//export nox_xxx_genReadExit_51F800
func nox_xxx_genReadExit_51F800(token C.int, file *C.FILE) C.int {
	return nox_mapgenReadExitNative_51F800(mapgenThemeByToken(token), file)
}
