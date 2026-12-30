package legacy

/*
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "client__gui__window.h"

*/
import "C"

import "github.com/opennox/opennox/v1/client/gui"

func init() {
	npcDialogProcC = C.nox_xxx_guiDialog_479B00
	npcDialogTooltipC = C.sub_479D00
}

//export sub_479950
func sub_479950() C.int { return C.int(bool2int(closeNPCDialogChoice_479950())) }

//export sub_4799A0
func sub_4799A0() C.int { return C.int(CreateNPCDialogWindow_4799A0()) }

//export sub_479BE0
func sub_479BE0(win *nox_window, event C.int, arg, value C.uintptr_t) C.int {
	return C.int(gui.EventRespInt(handleNPCDialogPointerEvent_479BE0(nil, nil)))
}

//export sub_479C40
func sub_479C40(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawNPCDialogDoneButton_479C40(asWindow(win), asWindowData(draw)))
}

//export sub_479CB0
func sub_479CB0(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawNPCDialogBackground_479CB0(asWindow(win), asWindowData(draw)))
}

//export sub_479D00
func sub_479D00() C.int {
	ignoreNPCDialogTooltip_479D00(nil, nil, 0)
	return 1
}

//export sub_479D10
func sub_479D10() C.int {
	DestroyNPCDialogWindow_479D10()
	return 0
}
