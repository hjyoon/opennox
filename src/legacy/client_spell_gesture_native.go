package legacy

/*
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "client__gui__window.h"
*/
import "C"

import "unsafe"

func init() { clientSpellGestureDrawC_476E90 = unsafe.Pointer(C.sub_476E90) }

//export nox_client_setPhonemeFrame_476E00
func nox_client_setPhonemeFrame_476E00(iconIndex C.int) C.int {
	return C.int(setClientPhonemeFlashFrame_476E00(int32(iconIndex)))
}

//export sub_476E20
func sub_476E20() *nox_window { return (*nox_window)(CreateClientSpellGestureWindow_476E20()) }

//export sub_476E90
func sub_476E90(win *nox_window, data unsafe.Pointer) C.int {
	return C.int(drawClientSpellGestureWindow_476E90(nil, nil))
}

//export sub_49BB80
func sub_49BB80(spellID C.char) unsafe.Pointer {
	return startClientSpellGesture_49BB80(byte(spellID)).C()
}

//export sub_49BBB0
func sub_49BBB0() { ClearClientSpellGesture_49BBB0() }

//export sub_49BBC0
func sub_49BBC0() { AdvanceClientSpellGesture_49BBC0() }
