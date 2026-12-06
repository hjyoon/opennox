package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"

*/
import "C"

import "unsafe"

//export sub_4D39F0
func sub_4D39F0(directory *C.nox_cgo_const_char) C.int {
	if directory == nil {
		resetMapgenWorkspaceWithoutDirectory_4D3AA0()
		return 0
	}
	return C.int(initializeMapgenAreaArchive_4D39F0(GoStringP(unsafe.Pointer(directory))))
}
