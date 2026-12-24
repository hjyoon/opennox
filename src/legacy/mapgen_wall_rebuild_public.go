package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_527380
func sub_527380(point *C.float2) C.int {
	return C.int(bool2int(rebuildMapgenWallsAt_527380((*mapgenWorldPoint)(unsafe.Pointer(point)), nil, &mapgenWallBrush_97CB84().TileIndex)))
}

//export sub_527450
func sub_527450(point *C.uint32_t) C.int {
	if point == nil {
		return 0
	}
	grid := unsafe.Slice(point, 2)
	return C.int(rebuildMapgenWallRegion_527450(int32(grid[0]), int32(grid[1]), mapgenWallRebuildProductionAccess(nil, &mapgenWallBrush_97CB84().TileIndex)))
}
