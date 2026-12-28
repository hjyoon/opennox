package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"

*/
import "C"

// nox_xxx_quitMenuCanAutoSave_445830 retains the legacy ABI symbol. The stock
// GAME.EXE check is inlined at 00445A81.
//
//export nox_xxx_quitMenuCanAutoSave_445830
func nox_xxx_quitMenuCanAutoSave_445830() C.int {
	return C.int(bool2int(canAutoSaveFromEscapeMenu_445A81()))
}

//export nox_xxx_menuGameOnButton_445840
func nox_xxx_menuGameOnButton_445840(root *C.nox_window, event C.int, control *C.nox_window, unusedArg C.uintptr_t) C.int {
	return C.int(handleEscapeMenuButton_445840(asWindow(root), int(event), asWindow(control)))
}

//export sub_445C40
func sub_445C40() { ToggleEscapeMenu_445C40() }
