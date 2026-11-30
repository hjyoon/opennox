package legacy

/*
#include "client__gui__guiggovr.h"
#include "client__gui__window.h"
*/
import "C"

import "unsafe"

//export sub_49B4B0
func sub_49B4B0(raw *C.ushort) C.int {
	return C.int(showQuestGameOver((*byte)(unsafe.Pointer(raw))))
}

//export sub_49B6E0
func sub_49B6E0() C.int { return nox_client_questGameOverTimer_native_49B6E0() }
