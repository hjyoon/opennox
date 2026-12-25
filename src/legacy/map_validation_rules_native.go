package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export nox_xxx_mapValidateMB_4CF470
func nox_xxx_mapValidateMB_4CF470(name *C.char, expected C.int) C.int {
	if expected == 0 {
		return 6
	}
	if name == nil {
		return 0
	}
	return C.int(validateMapCRC_4CF470(GoString(name), uint32(expected), true))
}

//export sub_4D0670
func sub_4D0670(name *C.char) C.int {
	if !applyMapRuleConsoleFile_4D0670(GoString(name)) {
		return 0
	}
	return 1
}
