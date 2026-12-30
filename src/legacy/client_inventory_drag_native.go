package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export sub_4649B0
func sub_4649B0(drawable *C.nox_drawable, column, row C.int) C.int {
	return C.int(bool2int(placeInventoryDrawable_4649B0(asDrawable(drawable), int32(column), int32(row))))
}

//export sub_464BD0
func sub_464BD0(win *C.nox_window, event C.int, packed, extra C.uintptr_t) C.int {
	return C.int(handleInventoryPointer_464BD0(int(event), uintptr(packed)))
}
