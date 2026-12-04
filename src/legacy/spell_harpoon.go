package legacy

/*
#include "harpoon_collide_4eb6a0.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_harpoonBreakForPlr_537520
func nox_xxx_harpoonBreakForPlr_537520(player *nox_object_t) {
	Nox_xxx_harpoonBreakForPlr_537520(asObjectS(player))
}

//export nox_xxx_collideHarpoon_4EB6A0
func nox_xxx_collideHarpoon_4EB6A0(bolt, target *nox_object_t, collision *C.float) {
	harpoonCollideCall4EB6A0(
		asObjectS(bolt),
		asObjectS(target),
		unsafe.Pointer(collision),
	)
}

//export nox_xxx_updateHarpoon_54F380
func nox_xxx_updateHarpoon_54F380(bolt *nox_object_t) { Nox_xxx_updateHarpoon_54F380(asObjectS(bolt)) }
