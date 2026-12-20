package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "unsafe"

//export sub_51D5E0
func sub_51D5E0(position *C.float2) C.int {
	return C.int(placeMapgenTile_51D5E0((*mapgenWorldPoint)(unsafe.Pointer(position))))
}
