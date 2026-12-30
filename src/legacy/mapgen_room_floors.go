package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_5244D0
func sub_5244D0(token C.int) C.int {
	return C.int(selectMapgenRoomSurface_5244D0(C.uint32_t(token)))
}

//export sub_524660
func sub_524660(a, b C.float) C.int {
	return C.int(bool2int(mapgenNearCoordinate_524660(a, b)))
}

//export nox_mapgenGenerateWallFloorNative_524680
func nox_mapgenGenerateWallFloorNative_524680(theme, room *C.uint8_t, surface *C.nox_mapgen_wall_floor_legacy) C.int {
	return generateMapgenRoomFloor_524680((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*mapgenRoomRecord)(unsafe.Pointer(room)), surface, nil)
}

//export nox_xxx_gen_524680
func nox_xxx_gen_524680(theme, room, surface C.int) C.int {
	return generateMapgenRoomFloor_524680((*mapgenThemeRecord)(unsafe.Pointer(mapgenThemeByToken(theme))), mapgenRoomByToken(uint32(room)),
		mapgenResolveWallFloor(C.uint32_t(surface)), nil)
}
