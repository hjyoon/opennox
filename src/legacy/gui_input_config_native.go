package legacy

/*
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__guiinput.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__optsback.h"
*/
import "C"

var inputBindingABI = inputBindingCallbacks{
	gameWindowProc_4C3A90:     C.sub_4C3A90,
	shellWindowProc_4CBE70:    C.sub_4CBE70,
	gameListProc_4C3CD0:       C.sub_4C3CD0,
	shellListProc_4CBF60:      C.sub_4CBF60,
	gameKeyColumnProc_4C3A60:  C.sub_4C3A60,
	shellKeyColumnProc_4CC140: C.sub_4CC140,
	gameCaptureProc_4C3EB0:    C.sub_4C3EB0,
	shellCaptureProc_4CC170:   C.sub_4CC170,
	shellStartOut_4CBB70:      C.sub_4CBB70,
	shellDoneOut_4CBBB0:       C.sub_4CBBB0,
	shellEntry_4CB880:         C.sub_4CB880,
}

//export sub_4C3500
func sub_4C3500() C.int { return C.int(CreateHiddenYesNoDialog_4C3500()) }

//export sub_4C35B0
func sub_4C35B0(cancel C.int) C.int { return C.int(closeGameInputBindings_4C35B0(cancel != 0)) }

//export sub_4C3A60
func sub_4C3A60(win *nox_window, eventCode C.int, valueWord, detailWord C.uintptr_t) C.int {
	return C.int(handleBindingKeyColumn_4C3A60(asWindow(win), int32(eventCode), uintptr(valueWord), uintptr(detailWord)))
}

//export sub_4C3620
func sub_4C3620() C.int { return C.int(gameInputBindings.applyBindings()) }

//export sub_4CBD30
func sub_4CBD30() C.int { return C.int(shellInputBindings.applyBindings()) }

//export sub_4C3760
func sub_4C3760() C.int { return C.int(InitGameInputBindings_4C3760()) }

//export sub_4C3CD0
func sub_4C3CD0(win *nox_window, eventCode C.int, valueWord, detailWord C.uintptr_t) C.int {
	return C.int(gameInputBindings.handleBindingListEvent(asWindow(win), int32(eventCode), uintptr(valueWord), uintptr(detailWord)))
}

//export sub_4CBF60
func sub_4CBF60(win *nox_window, eventCode C.int, valueWord, detailWord C.uintptr_t) C.int {
	return C.int(shellInputBindings.handleBindingListEvent(asWindow(win), int32(eventCode), uintptr(valueWord), uintptr(detailWord)))
}

//export sub_4C3EB0
func sub_4C3EB0(_ *nox_window, eventCode C.int, keyWord, keyTransition C.uintptr_t) C.int {
	return C.int(gameInputBindings.handleBindingCaptureEvent(int32(eventCode), uintptr(keyWord), uintptr(keyTransition)))
}

//export sub_4C3FC0
func sub_4C3FC0(key C.uint) C.int { return C.int(gameInputBindings.assignKeyboardKey(uint32(key))) }

//export sub_4C4100
func sub_4C4100(buttonWord C.uint) C.int {
	return C.int(gameInputBindings.assignMouseButton(uint32(buttonWord)))
}

//export sub_4C4220
func sub_4C4220() C.int { DestroyGameInputBindings_4C4220(); return 0 }

//export sub_4C4260
func sub_4C4260() { openInGameInputBindings_4C4260() }

//export sub_4C4280
func sub_4C4280() C.int { return C.int(bool2int(gameInputBindingsVisible_4C4280())) }
