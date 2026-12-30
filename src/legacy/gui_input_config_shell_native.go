package legacy

/*
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__optsback.h"
*/
import "C"

//export sub_4CB880
func sub_4CB880() C.int { return C.int(openShellInputBindings_4CB880()) }

//export sub_4CBB70
func sub_4CBB70() C.int { return C.int(startShellInputSlideOut_4CBB70()) }

//export sub_4CBBB0
func sub_4CBBB0() C.int { return C.int(finishShellInputSlideOut_4CBBB0()) }

//export sub_4CC140
func sub_4CC140(win *nox_window, eventCode C.int, valueWord, detailWord C.uintptr_t) C.int {
	return C.int(handleMenuBindingKeyColumn_4CC140(asWindow(win), int32(eventCode), uintptr(valueWord), uintptr(detailWord)))
}

//export sub_4CC170
func sub_4CC170(_ *nox_window, eventCode C.int, keyWord, keyTransition C.uintptr_t) C.int {
	return C.int(handleMenuBindingCapture_4CC170(int32(eventCode), uintptr(keyWord), uintptr(keyTransition)))
}

//export sub_4CC280
func sub_4CC280(key C.uint) C.int { return C.int(assignMenuKeyboardBinding_4CC280(uint32(key))) }

//export sub_4CC3C0
func sub_4CC3C0(buttonWord C.uint) C.int {
	return C.int(assignMenuMouseBinding_4CC3C0(uint32(buttonWord)))
}
