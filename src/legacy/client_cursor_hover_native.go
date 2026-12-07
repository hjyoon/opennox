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
	return C.uint(HighlightedDrawableNetCode_476F40())
}

//export nox_xxx_clientEnumHover_476FA0
func nox_xxx_clientEnumHover_476FA0() { UpdateCursorTargets_476FA0() }

//export nox_xxx_clientOnCursorHover_477050
func nox_xxx_clientOnCursorHover_477050(dr *nox_drawable, data unsafe.Pointer) {
	if data == nil {
		considerCursorDrawable_477050(asDrawable(dr), nil)
		return
	}
	pt := (*C.nox_point)(data)
	pos := image.Pt(int(pt.x), int(pt.y))
	considerCursorDrawable_477050(asDrawable(dr), &pos)
}

//export nox_xxx_cursorSetTooltip_4776B0
func nox_xxx_cursorSetTooltip_4776B0(text *wchar2_t) {
	SetCursorTooltipUTF16_4776B0((*uint16)(unsafe.Pointer(text)))
}
