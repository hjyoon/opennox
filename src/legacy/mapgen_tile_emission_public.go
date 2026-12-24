package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "unsafe"

//export sub_51D5E0
func sub_51D5E0(position *C.float2) C.int {
	return C.int(placeMapgenTileABI_51D5E0((*mapgenWorldPoint)(unsafe.Pointer(position))))
}

func placeMapgenTileABI_51D5E0(position *mapgenWorldPoint) uintptr {
	return uintptr(placeMapgenTile_51D5E0(position, func(point *mapgenWorldPoint) bool {
		return rebuildMapgenWallsAt_527380(point, nil, &mapgenWallBrush_97CB84().TileIndex)
	}))
}
