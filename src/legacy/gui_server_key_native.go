package legacy

/*
#include "GAME3_1.h"
#include "client__gui__window.h"
*/
import "C"

import "unsafe"

func init() { serverKeySharingProcC = unsafe.Pointer(C.sub_4BFCD0) }

//export sub_4BFB70
func sub_4BFB70(mode C.int) { setServerKeySharingMode_4BFB70(int32(mode)) }

//export sub_4BFBB0
func sub_4BFBB0(request *C.uint32_t) {
	requestServerKeySharingVisibility_4BFBB0(uintptr(unsafe.Pointer(request)))
}

//export sub_4BFBF0
func sub_4BFBF0() C.int { showServerKeySharingWindow_4BFBF0(); return 0 }

//export sub_4BFC70
func sub_4BFC70() C.int { hideServerKeySharingWindow_4BFC70(); return 0 }

//export sub_4BFC90
func sub_4BFC90() C.int { return C.int(LoadServerKeySharingWindow_4BFC90()) }

//export sub_4BFCD0
func sub_4BFCD0(win *nox_window, event C.int, control *nox_window, arg C.uintptr_t) C.int {
	return C.int(handleServerKeySharingEvent_4BFCD0(int(event), asWindow(control)))
}

//export sub_4BFD10
func sub_4BFD10() { DestroyServerKeySharingWindow_4BFD10() }
