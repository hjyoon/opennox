package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export nox_xxx_mapGenStart_4D4320
func nox_xxx_mapGenStart_4D4320() C.int {
	return C.int(generateServerMap_4D4320(generateMapAttempt_4D44E0, nil))
}

//export nox_xxx_mapGenStartAlt_4D5F30
func nox_xxx_mapGenStartAlt_4D5F30() C.int {
	return C.int(generateMapInMemory_4D5F30(generateMapAttempt_4D44E0))
}
