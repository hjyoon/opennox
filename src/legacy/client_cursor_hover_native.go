package legacy

/*
#include "GAME2_2.h"

*/
import "C"

import (
	"image"
	"unsafe"
)

//export nox_xxx_packetGetMarshall_476F40
func nox_xxx_packetGetMarshall_476F40() C.uint {
	return C.uint(Nox_xxx_packetGetMarshall_476F40())
}

//export nox_xxx_clientEnumHover_476FA0
func nox_xxx_clientEnumHover_476FA0() { Nox_xxx_clientEnumHover_476FA0() }

//export nox_xxx_clientOnCursorHover_477050
func nox_xxx_clientOnCursorHover_477050(dr *nox_drawable, data unsafe.Pointer) {
	if data == nil {
		clientOnCursorHover(asDrawable(dr), nil)
		return
	}
	pt := (*C.nox_point)(data)
	pos := image.Pt(int(pt.x), int(pt.y))
	clientOnCursorHover(asDrawable(dr), &pos)
}

//export nox_xxx_cursorSetTooltip_4776B0
func nox_xxx_cursorSetTooltip_4776B0(text *wchar2_t) {
	dst := cursorTooltipBuffer()
	if text == nil {
		dst[0] = 0
		return
	}
	for i := range len(dst) - 1 {
		word := *(*uint16)(unsafe.Add(unsafe.Pointer(text), i*2))
		dst[i] = word
		if word == 0 {
			return
		}
	}
	dst[len(dst)-1] = 0
}
