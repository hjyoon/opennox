package legacy

/*
#include "defs.h"
*/
import "C"

//export nox_xxx_updateToggle_53B060
func nox_xxx_updateToggle_53B060(unit *nox_object_t) C.char {
	return C.char(updateToggle53B060(asObjectS(unit)))
}

//export nox_xxx_updateTrigger_53B1B0
func nox_xxx_updateTrigger_53B1B0(unit *nox_object_t) C.char {
	return C.char(updateTrigger53B1B0(asObjectS(unit)))
}

//export nox_xxx_updateSwitch_53B320
func nox_xxx_updateSwitch_53B320(unit *nox_object_t) C.char {
	return C.char(updateSwitch53B320(asObjectS(unit)))
}
