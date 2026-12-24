package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_server_mapRWFloorMap_422230
func nox_server_mapRWFloorMap_422230(region unsafe.Pointer) C.int {
	return C.int(bool2int(ReadWriteMapFloor_422230(nil, (*ntype.MapRegionCorners)(region)) == nil))
}

//export nox_xxx_tile_422C10
func nox_xxx_tile_422C10(version C.int, region unsafe.Pointer) C.int {
	cf := cryptfile.Global()
	if cf == nil || int16(version) < floorMapDenseVersion {
		return 0
	}
	return C.int(bool2int(transferDenseFloorMap_422C10(cf, liveFloorMapGrid(), (*ntype.MapRegionCorners)(region), nil) == nil))
}

//export nox_xxx_tileReadOne_422A40
func nox_xxx_tileReadOne_422A40(_ C.int, fields *C.uint32_t, subtiles **C.nox_tile_list_node_t) C.uchar {
	cf := cryptfile.Global()
	if cf == nil {
		return 0
	}
	err := transferFloorLayer_422A40(cf, (*floorTileFields)(unsafe.Pointer(fields)), (**tileListNativeNode411350)(unsafe.Pointer(subtiles)), false, nil)
	return C.uchar(bool2int(err == nil))
}
