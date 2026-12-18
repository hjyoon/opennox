package legacy

/*
#include "GAME1_1.h"
#include "GAME5_2.h"
#include "cgo_const.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_57AAA0
func sub_57AAA0(filename *C.nox_cgo_const_char, data *C.char, ruleList *C.int) C.char {
	return C.char(saveMapRuleFile_57AAA0(GoString((*C.char)(filename)), (*server.GameSettingsRecord)(unsafe.Pointer(data)),
		(*intrusiveListNode425760)(unsafe.Pointer(ruleList))))
}
