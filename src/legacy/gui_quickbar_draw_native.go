package legacy

/*
#include "client__gui__guispell.h"
*/
import "C"

//export sub_45F9B0
func sub_45F9B0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuickbarSpellSet_45F9B0(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_quickbarDraw_45FAC0
func nox_xxx_quickbarDraw_45FAC0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuickbarTrapSet_45FAC0(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_quickBarDrawFn_45FBD0
func nox_xxx_quickBarDrawFn_45FBD0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuickbarAbility_45FBD0(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_quickBarWarriorDraw_45FDE0
func nox_xxx_quickBarWarriorDraw_45FDE0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuickbarSpell_45FDE0(asWindow(win), asWindowData(draw)))
}
