package legacy

/*
#include "GAME1_3.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_3.h"
#include "client__gui__guibook.h"
#include "client__gui__guiinv.h"
#include "client__gui__guiquit.h"

*/
import "C"

import (
	"unsafe"
)

func init() { questGameOverProcC = unsafe.Pointer(C.sub_49B420) }

//export sub_49B3E0
func sub_49B3E0() C.int { return C.int(Sub_49B3E0()) }

//export sub_49B420
func sub_49B420(win *nox_window, event C.int, arg, value C.uintptr_t) C.int {
	return C.int(handleQuestGameOver(int(event), uintptr(arg)))
}

//export sub_49B490
func sub_49B490() C.int { return C.int(destroyQuestGameOver()) }

//export sub_49B6B0
func sub_49B6B0() C.int { hideQuestGameOver(); return 0 }

//export nox_xxx_consoleEsc_49B7A0
func nox_xxx_consoleEsc_49B7A0() {
	if nox_xxx_guiCursor_477600() != 0 || nox_video_inFadeTransition_44E0D0() != 0 {
		return
	}
	closed := sub_460660() != 0
	if sub_46A6A0() != 0 || closed {
		return
	}
	if sub_45D9B0() == 1 {
		sub_45D870()
		return
	}

	// Each handler runs before testing whether this Escape was consumed.
	closed = sub_4BFE40() != 0
	closed = nox_xxx_quickBarClose_4606B0() != 0 || closed
	closed = sub_462740() != 0 || closed
	if sub_44A4E0() != 0 || closed {
		return
	}
	switch sub_479590() {
	case 2, 3, 4:
		sub_4795A0(1)
		return
	}
	if sub_478040() != 0 || sub_479950() != 0 {
		return
	}

	closed = Sub_467C10() != 0
	closed = nox_xxx_bookHideMB_45ACA0(0) != 0 || closed
	closed = nox_gui_console_Hide_4512B0() != 0 || closed
	closed = sub_446780() != 0 || closed
	closed = nox_xxx_guiServerOptionsTryHide_4574D0() != 0 || closed
	closed = sub_48CAD0() != 0 || closed
	closed = sub_4AD9B0(1) != 0 || closed
	closed = sub_4C35B0(1) != 0 || closed
	if sub_46D6F0() != 0 || closed {
		return
	}
	if nox_xxx_game_4DCCB0() != 0 {
		sub_445C40()
	} else {
		nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
	}
}
