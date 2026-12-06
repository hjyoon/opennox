package legacy

/*
#include "client__network__deathmsg.h"
*/
import "C"

import "unsafe"

//export sub_4952E0
func sub_4952E0(data *C.uint16_t) C.int {
	return C.int(printDeathFeedMessage_4952E0((*[4]uint16)(unsafe.Pointer(data))))
}
