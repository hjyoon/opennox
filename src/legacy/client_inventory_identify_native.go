package legacy

/*
#include "GAME2_1.h"
*/
import "C"

import "unsafe"

//export sub_4627F0
func sub_4627F0(origin *C.uint32_t) C.uintptr_t {
	pos := unsafe.Slice(origin, 2)
	return C.uintptr_t(drawInventoryIdentify_4627F0(int(int32(pos[0])), int(int32(pos[1]))))
}
