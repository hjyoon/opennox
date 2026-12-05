package legacy

/*
#include "GAME4_2.h"
*/
import "C"

//export nox_xxx_frameCounterSetCopyToNextFrame_5281D0
func nox_xxx_frameCounterSetCopyToNextFrame_5281D0() C.int {
	return C.int(setMonsterSightScanOverrideFromGameFrame(1))
}

//export nox_xxx_frameCounterSetCopy_5281E0
func nox_xxx_frameCounterSetCopy_5281E0() C.int {
	return C.int(setMonsterSightScanOverrideFromGameFrame(0))
}
