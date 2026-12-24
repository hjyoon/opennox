package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenReadWallFloorNative_51FE00
func nox_mapgenReadWallFloorNative_51FE00(definition *C.nox_mapgen_decor_definition_legacy, file *C.FILE) *C.nox_mapgen_wall_floor_legacy {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readWallFloor(definition)
}

//export nox_xxx_genDecorReadWallFloor_51FE00
func nox_xxx_genDecorReadWallFloor_51FE00(definitionToken C.int, file *C.FILE) *C.char {
	definition := mapgenResolveDecorDefinition(C.uint32_t(definitionToken))
	return (*C.char)(unsafe.Pointer(nox_mapgenReadWallFloorNative_51FE00(definition, file)))
}

//export nox_mapgenReadDecorFillNative_51FEC0
func nox_mapgenReadDecorFillNative_51FEC0(surface *C.nox_mapgen_wall_floor_legacy, kind C.int, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readDecorFill(surface, kind)
}

//export sub_51FEC0
func sub_51FEC0(surfaceToken, kind C.int, file *C.FILE) C.int {
	surface := mapgenResolveWallFloor(C.uint32_t(surfaceToken))
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readDecorFill(surface, kind)
}

//export nox_xxx_mapgenCheckSettings_520AD0
func nox_xxx_mapgenCheckSettings_520AD0(settings *C.int) C.int {
	return mapgenCheckDecorSettings((*mapgenDecorSettings)(unsafe.Pointer(settings)))
}
