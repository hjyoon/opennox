package legacy

/*
#include "GAME1_1.h"
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_wallGet_426A30
func nox_xxx_wallGet_426A30() C.int {
	return C.int(memmap.Uint32(0x5D4594, mapWallFlags))
}

//export nox_xxx_mapGetWallSize_426A70
func nox_xxx_mapGetWallSize_426A70() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, mapWallOffsetX))
}

//export nox_xxx_mapWall_426A80
func nox_xxx_mapWall_426A80(offset *C.int) {
	words := (*[2]C.int)(unsafe.Pointer(offset))
	*memmap.PtrUint32(0x5D4594, mapWallOffsetX) = uint32(words[0])
	*memmap.PtrUint32(0x5D4594, mapWallOffsetY) = uint32(words[1])
}

//export nox_xxx_mapSaveMap_51E010
func nox_xxx_mapSaveMap_51E010(path *C.char, compress C.int) C.int {
	return C.int(bool2int(Nox_xxx_mapSaveMap_51E010(GoString(path), int(compress))))
}

//export nox_xxx_map_51E140
func nox_xxx_map_51E140() C.int { return C.int(bool2int(writeGeneratedMap51E140())) }
