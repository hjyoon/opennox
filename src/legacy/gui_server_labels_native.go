package legacy

/*
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "noxstring.h"
*/
import "C"

import "unsafe"

//export sub_457FE0
func sub_457FE0() C.int { return C.int(updateServerLadderLabel_457FE0()) }

//export sub_4580E0
func sub_4580E0(name *C.char) C.int {
	return C.int(updateServerSettingsLabels_4580E0((*byte)(unsafe.Pointer(name))))
}

//export sub_459CD0
func sub_459CD0() C.int { return C.int(updateServerTeamCountLabel_459CD0()) }

func serverOptionsText(offset uintptr) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(serverOptionsTextBuffer(offset)))
}
