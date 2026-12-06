package legacy

/*
#include "game2_server_bridge.h"
*/
import "C"

//export nox_xxx_guiServerOptionsProcPre_4585D0
func nox_xxx_guiServerOptionsProcPre_4585D0(_ *C.nox_window, event C.uint, first, second C.uintptr_t) C.int {
	return C.int(handleServerOptionEvent_4585D0(int(event), uintptr(first), uintptr(second)))
}
