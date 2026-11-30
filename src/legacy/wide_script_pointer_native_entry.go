package legacy

/*
#include "defs.h"
*/
import "C"

import "unsafe"

//export sub_512E80
func sub_512E80(value *C.wchar2_t) C.int {
	return C.int(storeScriptWideString((*uint16)(unsafe.Pointer(value))))
}
