package legacy

/*
#include "client__gui__window.h"
*/
import "C"
import (
	"unsafe"
)

//export sub_4C26F0
func sub_4C26F0(win *nox_window, _ *C.nox_window_data) int32 {
	return int32(DrawSummonCommandPopup_4C26F0(AsWindowP(unsafe.Pointer(win))))
}
