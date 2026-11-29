package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_genDecorReadOccurConstraint_520810
func nox_xxx_genDecorReadOccurConstraint_520810(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorConstraint(token, unsafe.Pointer(file))
}

//export nox_xxx_genDecorReadOccurLimit_5208D0
func nox_xxx_genDecorReadOccurLimit_5208D0(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorLimit(token, unsafe.Pointer(file))
}

//export nox_xxx_genDecorReadFrequency_520910
func nox_xxx_genDecorReadFrequency_520910(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorFrequency(token, unsafe.Pointer(file))
}

//export nox_xxx_genDecorReadRoomSizeCon_5209F0
func nox_xxx_genDecorReadRoomSizeCon_5209F0(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorRoomSize(token, unsafe.Pointer(file))
}

//export nox_xxx_genDecorReadDoor_520A90
func nox_xxx_genDecorReadDoor_520A90(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorDoor(token, unsafe.Pointer(file))
}

//export nox_xxx_genDecorReadDoubleDoor_520AB0
func nox_xxx_genDecorReadDoubleDoor_520AB0(token C.int, file *C.FILE) C.int {
	return mapgenReadDecorDoubleDoor(token, unsafe.Pointer(file))
}
