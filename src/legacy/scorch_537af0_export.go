package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_xxx_sMakeScorch_537AF0
func nox_xxx_sMakeScorch_537AF0(pos *C.float, kind C.int) {
	if pos == nil {
		return
	}
	makeScorchCall537AF0(*(*types.Pointf)(unsafe.Pointer(pos)), int(kind))
}

//export nox_xxx_scorchInit_537BD0
func nox_xxx_scorchInit_537BD0() C.int {
	return C.int(GetServer().S().ScorchInit537BD0())
}
