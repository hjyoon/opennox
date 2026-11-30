package legacy

/*
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "client__gui__window.h"
*/
import "C"

import "unsafe"

func init() { clientGestureDrawC = unsafe.Pointer(C.sub_476E90) }

//export nox_client_setPhonemeFrame_476E00
func nox_client_setPhonemeFrame_476E00(gesture C.int) C.int {
	return C.int(setClientGestureFrame(int32(gesture)))
}

//export sub_476E20
func sub_476E20() *nox_window { return (*nox_window)(Sub_476E20()) }

//export sub_476E90
func sub_476E90(win *nox_window, data unsafe.Pointer) C.int {
	return C.int(drawClientGestureWindow(nil, nil))
}

//export sub_49BB80
func sub_49BB80(id C.char) unsafe.Pointer { return startClientSpellGesture(byte(id)).C() }

//export sub_49BBB0
func sub_49BBB0() { Sub_49BBB0() }

//export sub_49BBC0
func sub_49BBC0() { Sub_49BBC0() }
