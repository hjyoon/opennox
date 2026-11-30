package legacy

/*
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__optsback.h"
*/
import "C"

//export sub_4CB880
func sub_4CB880() C.int { return C.int(showShellInputBindings()) }

//export sub_4CBB70
func sub_4CBB70() C.int { return C.int(shellInputStartOut()) }

//export sub_4CBBB0
func sub_4CBBB0() C.int { return C.int(shellInputDoneOut()) }

//export sub_4CC140
func sub_4CC140(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return sub_4C3A60(win, event, a, b)
}

//export sub_4CC170
func sub_4CC170(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(shellInputBindings.handleCapture(int32(event), uintptr(a), uintptr(b)))
}

//export sub_4CC280
func sub_4CC280(key C.uint) C.int { return C.int(shellInputBindings.setKey(uint32(key))) }

//export sub_4CC3C0
func sub_4CC3C0(key C.uint) C.int { return C.int(shellInputBindings.setButton(uint32(key))) }
