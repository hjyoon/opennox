package legacy

/*
#include "spell_projectile_collide_4e9500.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_spellFlyCollide_4E9500
func nox_xxx_spellFlyCollide_4E9500(
	projectile, other *C.nox_object_t,
	collision *C.float,
) {
	spellProjectileCollideCall4E9500(
		asObjectS((*nox_object_t)(projectile)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
