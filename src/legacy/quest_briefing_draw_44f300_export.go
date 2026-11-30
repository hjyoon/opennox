package legacy

/*
#include "client__gui__guibrief.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

//export sub_44F300
func sub_44F300(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(questBriefingDrawCall44F300((*gui.Window)(unsafe.Pointer(win)), (*gui.WindowData)(unsafe.Pointer(draw))))
}

func questBriefingDrawCEntry44F300(win *gui.Window, draw *gui.WindowData) int32 {
	return int32(C.sub_44F300((*C.nox_window)(unsafe.Pointer(win)), (*C.nox_window_data)(unsafe.Pointer(draw))))
}
