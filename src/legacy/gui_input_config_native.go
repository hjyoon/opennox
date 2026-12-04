package legacy

/*
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__guiinput.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__optsback.h"
*/
import "C"

var inputBindingIDs = inputBindingWindowIdentities{
	gameRoot:      C.sub_4C3A90,
	shellRoot:     C.sub_4CBE70,
	gameList:      C.sub_4C3CD0,
	shellList:     C.sub_4CBF60,
	gameListKey:   C.sub_4C3A60,
	shellListKey:  C.sub_4CC140,
	gameCapture:   C.sub_4C3EB0,
	shellCapture:  C.sub_4CC170,
	shellStartOut: C.sub_4CBB70,
	shellDoneOut:  C.sub_4CBBB0,
	shellEntry:    C.sub_4CB880,
}

//export sub_4C3500
func sub_4C3500() C.int { return C.int(CreateHiddenYesNoDialog_4C3500()) }

//export sub_4C35B0
func sub_4C35B0(cancel C.int) C.int { return C.int(closeGameInputBindings_4C35B0(cancel != 0)) }

//export sub_4C3A60
func sub_4C3A60(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(inputBindingKeyProc(asWindow(win), int32(event), uintptr(a), uintptr(b)))
}

//export sub_4C3620
func sub_4C3620() C.int { return C.int(gameInputBindings.apply()) }

//export sub_4CBD30
func sub_4CBD30() C.int { return C.int(shellInputBindings.apply()) }

//export sub_4C3760
func sub_4C3760() C.int { return C.int(InitGameInputBindings_4C3760()) }

//export sub_4C3CD0
func sub_4C3CD0(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(gameInputBindings.handleList(asWindow(win), int32(event), uintptr(a), uintptr(b)))
}

//export sub_4CBF60
func sub_4CBF60(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(shellInputBindings.handleList(asWindow(win), int32(event), uintptr(a), uintptr(b)))
}

//export sub_4C3EB0
func sub_4C3EB0(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(gameInputBindings.handleCapture(int32(event), uintptr(a), uintptr(b)))
}

//export sub_4C3FC0
func sub_4C3FC0(key C.uint) C.int { return C.int(gameInputBindings.setKey(uint32(key))) }

//export sub_4C4100
func sub_4C4100(key C.uint) C.int { return C.int(gameInputBindings.setButton(uint32(key))) }

//export sub_4C4220
func sub_4C4220() C.int { DestroyGameInputBindings_4C4220(); return 0 }

//export sub_4C4260
func sub_4C4260() { openInGameInputBindings() }

//export sub_4C4280
func sub_4C4280() C.int { return C.int(bool2int(inGameInputBindingsVisible())) }
