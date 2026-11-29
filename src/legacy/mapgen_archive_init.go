package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4D39F0
func sub_4D39F0(directory *C.nox_cgo_const_char) C.int {
	if directory == nil {
		mapgenResetWorkspaceSettings()
		for i, path := range [...]uintptr{42152, 40104, 36008, 38056} {
			*memmap.PtrUint8(0x973F18, path) = *memmap.PtrUint8(0x5D4594, uintptr(1549780+4*i))
		}
		nox_xxx_mapReset_5028E0()
		return 0
	}
	return C.int(mapgenInitializeAreaArchive(GoStringP(unsafe.Pointer(directory))))
}
