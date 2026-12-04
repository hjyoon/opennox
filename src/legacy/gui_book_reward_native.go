package legacy

/*
#include "client__gui__guibook.h"
*/
import "C"

import "unsafe"

//export nox_xxx_bookDrawFn_45C7D0
func nox_xxx_bookDrawFn_45C7D0(data *C.uint32_t) C.int {
	return C.int(drawBookReward(AsWindowP(unsafe.Pointer(data)), nil))
}

//export sub_45D870
func sub_45D870() { FinishBookRewardAnimation_45D870() }
