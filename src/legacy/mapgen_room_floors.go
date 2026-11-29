package legacy

/*
#include <float.h>
#include "GAME4_2.h"

enum { nox_mapgen_float_eval_method = FLT_EVAL_METHOD };
*/
import "C"

//export sub_5244D0
func sub_5244D0(token C.int) C.int {
	return C.int(selectMapgenRoomSurface(C.uint32_t(token)))
}

//export sub_524660
func sub_524660(a, b C.float) C.int {
	return C.int(bool2int(mapgenNearCoordinate(a, b)))
}

//export nox_mapgenGenerateWallFloorNative_524680
func nox_mapgenGenerateWallFloorNative_524680(theme, room *C.uint8_t, surface *C.nox_mapgen_wall_floor_legacy) C.int {
	return generateMapgenRoomFloor(theme, room, surface)
}

//export nox_xxx_gen_524680
func nox_xxx_gen_524680(theme, room, surface C.int) C.int {
	return nox_mapgenGenerateWallFloorNative_524680(mapgenThemeByToken(theme), mapgenThemeByToken(room),
		mapgenResolveWallFloor(C.uint32_t(surface)))
}
