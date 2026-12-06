package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
#include "cgo_const.h"
*/
import "C"

//export nox_xxx_mapGenStep_4D44E0
func nox_xxx_mapGenStep_4D44E0() C.int { return C.int(generateMapAttempt_4D44E0()) }
