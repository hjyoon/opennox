package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenCheckRoomType_5238F0
func nox_xxx_mapGenCheckRoomType_5238F0(kind *C.int) C.int {
	return C.int(bool2int(mapgenIsHall(uint32(*kind))))
}

//export sub_523920
func sub_523920(kind C.int) C.int {
	return mapgenHallDirection_523920(kind)
}

//export sub_523970
func sub_523970(kind C.int) C.int {
	return mapgenHallTurnBack_523970(kind)
}

//export sub_5239B0
func sub_5239B0(kind C.int) C.int {
	return mapgenHallOppositeReturnDirection_5239B0(kind)
}

//export nox_mapgenMakeHallStructNative_523E30
func nox_mapgenMakeHallStructNative_523E30(kind, width, depth C.int) *C.float {
	return (*C.float)(unsafe.Pointer(allocateMapgenHall(kind, width, depth)))
}

//export sub_523E30
func sub_523E30(kind, width, depth C.int) *C.float {
	return nox_mapgenMakeHallStructNative_523E30(kind, width, depth)
}

//export nox_mapgenMakeHallNative_523EC0
func nox_mapgenMakeHallNative_523EC0(raw *C.uint8_t, kind, size C.int) *C.float {
	return (*C.float)(unsafe.Pointer(makeMapgenHall((*mapgenThemeAlgorithm)(unsafe.Pointer(raw)), kind, size)))
}

//export nox_xxx_mapGenMakeHall_523EC0
func nox_xxx_mapGenMakeHall_523EC0(theme, kind, size C.int) *C.float {
	return nox_mapgenMakeHallNative_523EC0(mapgenThemeByToken(theme), kind, size)
}
