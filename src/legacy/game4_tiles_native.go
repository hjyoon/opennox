package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME3_2.h"

*/
import "C"

import (
	"math"
	"unsafe"
)

//export nox_xxx_tileAllocTileInCoordList_5040A0
func nox_xxx_tileAllocTileInCoordList_5040A0(x, y C.int, rawKind C.float) *C.nox_tile_coord_entry_t {
	entry := mapStageFloorTile5040A0(int32(x), int32(y), byte(math.Float32bits(float32(rawKind))))
	return (*C.nox_tile_coord_entry_t)(unsafe.Pointer(entry))
}

//export nox_xxx_tileInit_504150
func nox_xxx_tileInit_504150(x, y C.int) C.int {
	return C.int(placeMapgenStagedTiles(int32(x), int32(y), nil))
}
