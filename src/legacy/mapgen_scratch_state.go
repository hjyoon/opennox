package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_tileInitdataClear_4D3C50
func nox_xxx_tileInitdataClear_4D3C50(state *C.nox_cgo_const_void) {
	restoreMapgenTileState_4D3C50((*[72]byte)(unsafe.Pointer(state)))
}

//export sub_4D3C70
func sub_4D3C70() *C.uchar {
	// The original callers copy this block immediately after getting its address.
	packed := mapgenTileInitState()
	*packed = snapshotMapgenTileState_4D3C70()
	return (*C.uchar)(unsafe.Pointer(packed))
}

//export sub_4D42E0
func sub_4D42E0(name *C.nox_cgo_const_char) C.uint {
	src := (*byte)(unsafe.Pointer(name))
	size := C.uint(alloc.StrLen(src) + 1)
	copy(memmap.Slice(0x587000, mapgenAreaNameOffset_5B74E4)[:int(size)], unsafe.Slice(src, int(size)))
	return size
}

//export nox_xxx_getRandMapName_4D4310
func nox_xxx_getRandMapName_4D4310() *C.char {
	return (*C.char)(memmap.PtrOff(0x587000, mapgenAreaNameOffset_5B74E4))
}
