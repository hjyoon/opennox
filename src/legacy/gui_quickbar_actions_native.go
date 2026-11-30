package legacy

/*
#include "client__gui__guispell.h"

*/
import "C"

import (
	"unsafe"
)

func quickbarText(key string, line int32) *C.wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(quickbarStringsFile), line)
}

//export nox_xxx_spellPutInBox_45DEB0
func nox_xxx_spellPutInBox_45DEB0(data unsafe.Pointer, spell, x, y C.int) C.int {
	return C.int(putQuickbarSpellInBox(data, int32(spell), int32(x), int32(y)))
}

//export nox_client_buildTrap_45E040
func nox_client_buildTrap_45E040() {
	Nox_client_buildTrap_45E040()
}

//export nox_xxx_quickbarButtonBook_45F3F0
func nox_xxx_quickbarButtonBook_45F3F0() C.int {
	return C.int(quickbarBookTooltip())
}

//export sub_45F480
func sub_45F480(win *C.nox_window, unusedDraw *C.nox_window_data, unusedEvent C.int) C.int {
	return C.int(quickbarNuggetTooltip(asWindow(win)))
}

//export sub_460070
func sub_460070() C.int {
	return C.int(showQuickbarTrapControls())
}

//export nox_xxx_quickbarAddTrap_460EC0
func nox_xxx_quickbarAddTrap_460EC0(show C.int) *C.uint32_t {
	return (*C.uint32_t)(addQuickbarTrapControls(int32(show)))
}
