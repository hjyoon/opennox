package cfixture

/*
#include "GAME2_2.h"
#include "client__gui__tooltip.h"
*/
import "C"

import "unsafe"

func ClientAskInfoEntry4BF050(drawable unsafe.Pointer) *uint16 {
	return (*uint16)(unsafe.Pointer(C.nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(drawable))))
}

func CursorSetTooltipEntry4776B0(text *uint16) {
	C.nox_xxx_cursorSetTooltip_4776B0((*C.wchar2_t)(unsafe.Pointer(text)))
}
