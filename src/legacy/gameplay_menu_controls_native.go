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

func init() { questGameOverEventProcC_49B420 = unsafe.Pointer(C.sub_49B420) }

//export sub_49B3E0
func sub_49B3E0() C.int { return C.int(LoadQuestGameOverWindow_49B3E0()) }

//export sub_49B420
func sub_49B420(window *nox_window, eventCode C.int, sender, eventData C.uintptr_t) C.int {
	return C.int(handleQuestGameOverEvent_49B420(int(eventCode), uintptr(sender)))
}

//export sub_49B490
func sub_49B490() C.int { return C.int(destroyQuestGameOverWindow_49B490()) }

//export sub_49B6B0
func sub_49B6B0() C.int { hideQuestGameOverWindow_49B6B0(); return 0 }

//export nox_xxx_consoleEsc_49B7A0
func nox_xxx_consoleEsc_49B7A0() { Nox_xxx_consoleEsc_49B7A0() }
