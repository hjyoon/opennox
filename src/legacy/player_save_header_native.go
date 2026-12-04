package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import "unsafe"

var (
	_ [packedClientSaveInfoSize - int(C.sizeof_nox_savegame_xxx)]struct{}
	_ [int(C.sizeof_nox_savegame_xxx) - packedClientSaveInfoSize]struct{}
)

//export sub_41A000
func sub_41A000(path *C.char, output *C.nox_savegame_xxx) C.int {
	return C.int(bool2int(readPlayerSavePreview(GoString(path), unsafe.Pointer(output)) == nil))
}

//export nox_xxx_plrLoad_41A480
func nox_xxx_plrLoad_41A480(path *C.char) C.int {
	return C.int(bool2int(loadClientSaveHeader(GoString(path)) == nil))
}

//export sub_41CEE0
func sub_41CEE0(data unsafe.Pointer, all C.int) C.int {
	return C.int(bool2int(writeClientSaveHeader(data, all != 0) == nil))
}
