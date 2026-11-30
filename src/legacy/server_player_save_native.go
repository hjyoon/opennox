package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import "unsafe"

//export nox_xxx_cliPlrInfoLoadFromFile_41A2E0
func nox_xxx_cliPlrInfoLoadFromFile_41A2E0(path *C.char, index C.int) C.int {
	return C.int(bool2int(loadServerPlayerSave(GoString(path), int32(index)) == nil))
}

//export sub_41CAC0
func sub_41CAC0(path *C.char, output unsafe.Pointer) {
	data, err := serverPlayerSaveWire(GoString(path))
	if err == nil && output != nil {
		copy(unsafe.Slice((*byte)(output), len(data)), data)
	}
}
