package legacy

/*
#include "monster_generator_collide_4ebe10.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideMonsterGen_4EBE10
func nox_xxx_collideMonsterGen_4EBE10(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	monsterGeneratorCollideCall4EBE10(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
