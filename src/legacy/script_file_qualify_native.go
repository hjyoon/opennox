package legacy

/*
#include <stdio.h>
#include "cgo_const.h"
#include "server__script__file.h"
*/
import "C"

import "unsafe"

//export sub_543110
func sub_543110(sourceName *C.nox_cgo_const_char, offset *C.int) C.int {
	position := *(*[2]int32)(unsafe.Pointer(offset))
	return C.int(bool2int(qualifyMapgenScriptFile(GoStringP(unsafe.Pointer(sourceName)), position)))
}
