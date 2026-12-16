package legacy

/*
#include "GAME3.h"
#include "client__shell__selclass.h"
#include "client__shell__selcolor.h"
*/
import "C"

var classSelectionIDs = classSelectionIdentities{
	event:    C.sub_4A4A20,
	draw:     C.sub_4A49D0,
	startOut: C.sub_4A4970,
	doneOut:  C.sub_4A49A0,
	color:    C.nox_game_showSelColor_4A5D00,
}

//export sub_4A4A20
func sub_4A4A20(unusedWindow *C.nox_window, event C.int, source *C.nox_window, unusedArg C.int) C.int {
	return C.int(handleClassSelectionEvent_4A4A20(int(event), asWindow(source)))
}

//export sub_4A4B70
func sub_4A4B70(clearSlots C.int) C.uintptr_t {
	return C.uintptr_t(classSelectionInitialQuickbar_4A4B70(int32(clearSlots)))
}
