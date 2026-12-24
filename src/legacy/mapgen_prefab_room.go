package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

//export sub_526260
func sub_526260(raw *C.uint8_t, destination *C.float) C.longlong {
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	point := (*mapgenWaypointPoint)(unsafe.Pointer(destination))
	return C.longlong(legacyMapgenLayout.positionPrefabRoom_526260(room, point))
}

//export nox_xxx_mapGenPrefabMkRoom_526100
func nox_xxx_mapGenPrefabMkRoom_526100(theme, raw *C.uint8_t) C.int {
	bounds := (*mapgenThemeAlgorithm)(unsafe.Pointer(theme))
	prefab := (*mapgenThemePrefabRecord)(unsafe.Pointer(raw))
	return legacyMapgenLayout.makePrefabRoom_526100(bounds, prefab, nil)
}
