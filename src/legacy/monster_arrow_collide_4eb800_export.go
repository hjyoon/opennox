package legacy

/*
#include "monster_arrow_collide_4eb800.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideMonsterArrow_4EB800
func nox_xxx_collideMonsterArrow_4EB800(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	monsterArrowCollideCall4EB800(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
