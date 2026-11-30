package legacy

/*
#include "GAME2_3.h"
*/
import "C"

import "unsafe"

//export sub_495210
func sub_495210(data *C.uint8_t) C.int {
	return C.int(addDeathFeedMessage(unsafe.Slice((*byte)(unsafe.Pointer(data)), 11)))
}

//export sub_495430
func sub_495430() C.int { return C.int(drawDeathFeed()) }

//export sub_495500
func sub_495500(entry *C.int) C.uintptr_t {
	return C.uintptr_t(drawDeathFeedEntry((*deathFeedEntry)(unsafe.Pointer(entry))))
}

//export sub_4958F0
func sub_4958F0() C.int { return C.int(initDeathFeed()) }
