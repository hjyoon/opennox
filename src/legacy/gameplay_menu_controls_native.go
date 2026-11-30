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
func nox_xxx_consoleEsc_49B7A0() { Nox_xxx_consoleEsc_49B7A0() }
