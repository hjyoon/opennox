package legacy

/*
#include "GAME1_1.h"
#include "GAME1_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_server_mapRWWallMap_429B20
func nox_server_mapRWWallMap_429B20(region *C.uint32_t) C.int {
	return C.int(bool2int(ReadWriteMapWallGrid_429B20(nil, (*ntype.MapRegionCorners)(unsafe.Pointer(region)), nil) == nil))
}

//export sub_42A150
func sub_42A150(version C.short, region *C.uint32_t) C.int {
	cf := cryptfile.Global()
	if cf == nil {
		return 0
	}
	return C.int(bool2int(mapWallGridIO(cf, (*ntype.MapRegionCorners)(unsafe.Pointer(region)), int16(version), false, mapTransferMergesWalls(), nil) == nil))
}

//export sub_42A650
func sub_42A650(wallPtr *C.uchar) C.int {
	return C.int(bool2int(applyLegacyWallVariation_42A650(asWallP(unsafe.Pointer(wallPtr)), nil)))
}
