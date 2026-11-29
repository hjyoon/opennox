package legacy

/*
#include "common__system__team.h"
*/
import "C"

//export nox_xxx_wndGuiTeamCreate_4185B0
func nox_xxx_wndGuiTeamCreate_4185B0() C.int {
	Nox_xxx_wndGuiTeamCreate_4185B0()
	return 0
}

//export nox_xxx_teamAssignFlags_418640
func nox_xxx_teamAssignFlags_418640() C.int {
	Nox_xxx_teamAssignFlags_418640()
	return 0
}

//export nox_xxx_toggleAllTeamFlags_418690
func nox_xxx_toggleAllTeamFlags_418690(on C.int) *C.char {
	Nox_xxx_toggleAllTeamFlags_418690(int(on))
	return nil
}
