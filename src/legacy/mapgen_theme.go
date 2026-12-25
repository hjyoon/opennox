package legacy

/*
#include "GAME4_2.h"
#include "cgo_const.h"
#include "mapgen_theme_native.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenSpellIdByName_51E1D0
func nox_xxx_mapGenSpellIdByName_51E1D0(name *C.nox_cgo_const_char) C.int {
	return C.int(mapgenSpellIDByName(GoStringP(unsafe.Pointer(name))))
}

//export nox_mapgenReadThemeNative_51E260
func nox_mapgenReadThemeNative_51E260(record *C.int, name *C.nox_cgo_const_char) C.int {
	themeName := "(null)"
	if name != nil {
		themeName = GoStringP(unsafe.Pointer(name))
	}
	return mapgenReadTheme((*mapgenThemeRecord)(unsafe.Pointer(record)), themeName, nil)
}

//export nox_xxx_mapGenReadTheme_51E260
func nox_xxx_mapGenReadTheme_51E260(theme *C.int, token C.int) C.int {
	name := (*C.nox_cgo_const_char)(resolveMapgenPointer(uintptr(uint32(token))))
	return nox_mapgenReadThemeNative_51E260(theme, name)
}
