package legacy

/*
#include "GAME1_2.h"
#include "map_temp_lists_503f40.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

//export nox_server_mapRWWindowWalls_4292C0
func nox_server_mapRWWindowWalls_4292C0(region *C.uint32_t) C.int {
	return C.int(bool2int(mapRWTaggedWalls(nil, (*ntype.MapRegionCorners)(unsafe.Pointer(region)), mapWindowWalls) == nil))
}

//export nox_server_mapRWDestructableWalls_429530
func nox_server_mapRWDestructableWalls_429530(region *C.uint32_t) C.int {
	return C.int(bool2int(mapRWTaggedWalls(nil, (*ntype.MapRegionCorners)(unsafe.Pointer(region)), mapBreakableWalls) == nil))
}

//export nox_server_mapRWSecretWalls_4297C0
func nox_server_mapRWSecretWalls_4297C0(region *C.uint32_t) C.int {
	return C.int(bool2int(mapRWTaggedWalls(nil, (*ntype.MapRegionCorners)(unsafe.Pointer(region)), mapSecretWalls) == nil))
}

//export nox_xxx_wallBreakableCounterClear_429520
func nox_xxx_wallBreakableCounterClear_429520() {
	*memmap.PtrUint32(0x5D4594, mapBreakableWallNextIDOffset_689574) = 0
}

//export nox_xxx_wallSecretCounterClear_4297B0
func nox_xxx_wallSecretCounterClear_4297B0() {
	*memmap.PtrUint32(0x5D4594, mapSecretWallNextIDOffset_68957C) = 0
}
