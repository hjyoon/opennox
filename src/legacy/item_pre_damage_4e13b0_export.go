package legacy

/*
#include "item_pre_damage_4e13b0.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_itemApplyPreDamageEffect_4E13B0
func nox_xxx_itemApplyPreDamageEffect_4E13B0(targetp, sourcep, weaponp *C.nox_object_t, damagep *C.int32_t) C.int {
	return C.int(Nox_xxx_itemApplyPreDamageEffect_4E13B0(
		asObjectS((*nox_object_t)(targetp)), asObjectS((*nox_object_t)(sourcep)), asObjectS((*nox_object_t)(weaponp)),
		(*int32)(unsafe.Pointer(damagep)),
	))
}
