package legacy

/*
#include "GAME1_2.h"
#include "GAME2_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_server_mapRWMapInfo_42A6E0
func nox_server_mapRWMapInfo_42A6E0() C.int {
	return C.int(bool2int(Nox_server_mapRWMapInfo_42A6E0(nil, nil) == nil))
}

//export sub_469B90
func sub_469B90(source *C.int) C.int {
	values := (*[3]uint32)(unsafe.Pointer(source))
	color := ambientMapColor()
	for i := range color {
		color[i] = values[i]
	}
	return C.int(color[2])
}

//export nox_xxx_getAmbientColor_469BB0
func nox_xxx_getAmbientColor_469BB0() *C.char {
	return (*C.char)(unsafe.Pointer(ambientMapColor()))
}

//export sub_469FA0
func sub_469FA0() C.int {
	return C.int(memmap.Int32(0x5D4594, journalContentHeightOffset_6D8524))
}

//export nox_server_mapRWAmbientData_429200
func nox_server_mapRWAmbientData_429200() C.int {
	return C.int(bool2int(Nox_server_mapRWAmbientData_429200(cryptfile.Global(), nil) == nil))
}
