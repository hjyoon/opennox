package legacy

/*
#include "GAME5_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_57A1E0
func sub_57A1E0(data *C.int, filename *C.nox_cgo_const_char, notes *C.int, sources C.char, mode C.short) C.char {
	return readMapRuleDefaults57A1E0((*server.Settings2)(unsafe.Pointer(data)), (*C.char)(filename), notes, uint8(sources), uint16(mode))
}

func readMapRuleDefaults57A1E0(settings *server.Settings2, filename *C.char, notes *C.int, sources uint8, mode uint16) C.char {
	return C.char(readMapRuleDefaults(settings, (*byte)(unsafe.Pointer(filename)), (*intrusiveListNode425760)(unsafe.Pointer(notes)), sources, mode))
}
