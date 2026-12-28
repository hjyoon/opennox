package legacy

/*
#include "client__system__parsecmd.h"
#include "client__gui__guicon.h"
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_serverHandleClientConsole_443E90
func nox_xxx_serverHandleClientConsole_443E90(player *C.nox_playerInfo, action C.char, text *C.wchar2_t) C.int {
	return C.int(handlePlayerConsoleAction_443E90(asPlayerS(player), byte(action), (*uint16)(unsafe.Pointer(text))))
}
