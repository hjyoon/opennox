package legacy

/*
#include "GAME4_2.h"
*/
import "C"

//export sub_526260
func sub_526260(raw *C.uint8_t, destination *C.float) C.longlong {
	return C.longlong(mapgenPositionPrefabRoom(raw, destination))
}

//export nox_xxx_mapGenPrefabMkRoom_526100
func nox_xxx_mapGenPrefabMkRoom_526100(theme, raw *C.uint8_t) C.int {
	return makeMapgenPrefabRoom(theme, raw)
}
