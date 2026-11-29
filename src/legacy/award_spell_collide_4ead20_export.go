package legacy

/*
#include "award_spell_collide_4ead20.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideSpellPedestal_4EAD20
func nox_xxx_collideSpellPedestal_4EAD20(
	source, target *C.nox_object_t,
	collision *C.float,
) C.int {
	return C.int(awardSpellCollideCall4EAD20(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	))
}
