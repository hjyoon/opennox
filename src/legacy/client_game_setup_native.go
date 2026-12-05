package legacy

/*
#include "GAME2_3.h"
#include "client__gui__chathelp.h"
*/
import "C"

import "unsafe"

func init() { gameHelpProcC = unsafe.Pointer(C.nox_xxx_wnd_49C760) }

//export nox_xxx_cliShowHelpGui_49C560
func nox_xxx_cliShowHelpGui_49C560() { showClientGameHelp() }

//export nox_xxx_wnd_49C760
func nox_xxx_wnd_49C760(window *nox_window, event C.int, control *nox_window, argument C.uintptr_t) C.int {
	return C.int(handleGameHelpEvent(int(event), asWindow(control)))
}

//export sub_49C7A0
func sub_49C7A0() C.int { return C.int(closeClientGameHelp_49C7A0()) }
