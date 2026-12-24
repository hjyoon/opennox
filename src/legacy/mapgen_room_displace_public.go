package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_5212B0
func sub_5212B0(rawRoom *C.uint8_t, rawBlocker *C.uint32_t) C.int {
	room := (*mapgenRoomGeometry)(unsafe.Pointer(rawRoom))
	blocker := (*mapgenRoomGeometry)(unsafe.Pointer(rawBlocker))
	return C.int(bool2int(legacyMapgenLayout.shiftPrefabRoom(room, blocker)))
}
