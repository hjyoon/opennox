package legacy

/*
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "noxstring.h"

*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

//export nox_gui_gamemode_load_457410
func nox_gui_gamemode_load_457410() { loadServerOptionModeTitles_457410() }

//export nox_xxx_guiServerOptionsGetGametypeName_4573C0
func nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode C.short) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(serverOptionModeTitle_4573C0(noxflags.GameFlag(uint16(mode)))))
}

//export sub_457A10
func sub_457A10() { sizeServerOptionModeList_457A10() }

//export sub_459650
func sub_459650(title *C.wchar2_t) C.int {
	return C.int(serverOptionModeForTitle_459650((*uint16)(unsafe.Pointer(title))))
}

//export sub_459C10
func sub_459C10() C.int { return C.int(readServerOptionMode_459C10()) }

//export nox_xxx_windowServerOptionsFillGametypeList_4596A0
func nox_xxx_windowServerOptionsFillGametypeList_4596A0() { fillServerOptionModeList_4596A0() }

//export nox_xxx_options_457AA0
func nox_xxx_options_457AA0(_ C.int, flags *C.uint8_t) C.int {
	if *flags&4 != 0 {
		nox_xxx_cursorSetTooltip_4776B0(g2ServerLoad("AutoAssignOnTT", serverOptionsStringsFile, 446))
	} else {
		nox_xxx_cursorSetTooltip_4776B0(g2ServerLoad("AutoAssignOffTT", serverOptionsStringsFile, 450))
	}
	return 1
}

//export nox_xxx_options_457B00
func nox_xxx_options_457B00(_ C.int, flags *C.uint8_t) C.int {
	if *flags&4 != 0 {
		nox_xxx_cursorSetTooltip_4776B0(g2ServerLoad("TeamDamageOnTT", serverOptionsStringsFile, 465))
	} else {
		nox_xxx_cursorSetTooltip_4776B0(g2ServerLoad("TeamDamageOffTT", serverOptionsStringsFile, 469))
	}
	return 1
}
