package legacy

/*
#include "GAME1_1.h"
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_xxx_wallGet_426A30
func nox_xxx_wallGet_426A30() C.int {
	return C.int(memmap.Uint32(0x5D4594, mapTransferFlagsOffset_68902C))
}

//export nox_xxx_mapGetWallSize_426A70
func nox_xxx_mapGetWallSize_426A70() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, mapWallOriginXOffset_689020))
}

//export nox_xxx_mapWall_426A80
func nox_xxx_mapWall_426A80(origin *C.int) {
	coordinate := (*[2]C.int)(unsafe.Pointer(origin))
	SetMapWallOrigin_426A80(uint32(coordinate[0]), uint32(coordinate[1]))
}

//export nox_xxx_mapSaveMap_51E010
func nox_xxx_mapSaveMap_51E010(mapPath *C.char, compress C.int) C.int {
	return C.int(bool2int(SaveMapFile_51E010(GoString(mapPath), int(compress))))
}

//export nox_xxx_map_51E140
func nox_xxx_map_51E140() C.int {
	if err := writeSavedMapPayload_51E140(cryptfile.Global()); err != nil {
		_ = cryptfile.Close()
		return 0
	}
	return 1
}
