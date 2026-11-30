package legacy

/*
#include "common__object__modifier.h"
#include "common__strman.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_413480
func sub_413480(flag C.char) *wchar2_t {
	return (*wchar2_t)(itemEnchantmentTooltipCall413480(byte(flag)))
}

func itemEnchantmentTooltipCEntry413480(flag byte) unsafe.Pointer {
	return unsafe.Pointer(C.sub_413480(C.char(flag)))
}
