package legacy

/*
#include "GAME1_2.h"
#include "GAME2_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_430AA0
func sub_430AA0(mode C.int) C.int {
	return C.int(setPickupMouseButton_430AA0(int32(mode)))
}

//export nox_client_setMousePos_430B10
func nox_client_setMousePos_430B10(x, y C.int) {
	nox_client_changeMousePos_430A00(int32(x), int32(y), true)
}

//export sub_430B50
func sub_430B50(left, top, right, bottom C.int) C.int {
	setViewportClipBounds_430B50(int32(left), int32(top), int32(right), int32(bottom))
	return bottom
}

//export sub_431370
func sub_431370() C.int {
	return C.int(bool2int(sub_488B60() != 0))
}

//export sub_431380
func sub_431380() {
	sub_488BA0()
	sub_4896E0()
}

//export nox_xxx_getHostInfoPtr_431770
func nox_xxx_getHostInfoPtr_431770() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 807172))
}

//export nox_xxx_initTime_435570
func nox_xxx_initTime_435570() C.longlong { return C.longlong(resetRoundEndDisplayTimer_435570()) }

//export sub_435690
func sub_435690(dst *C.uint32_t) *C.uint32_t {
	if dst != nil {
		var center [2]int32
		if GetClient != nil {
			if front := GetClient(); front != nil {
				center = front.Cli().PreviousCameraCenter_69A6F8()
			}
		}
		previousCenter := unsafe.Slice(dst, 2)
		previousCenter[0] = C.uint32_t(center[0])
		previousCenter[1] = C.uint32_t(center[1])
	}
	return dst
}

//export sub_435700
func sub_435700(text *wchar2_t, style C.int) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(setRoundEndOverlayText_435700((*uint16)(unsafe.Pointer(text)), int32(style))))
}
