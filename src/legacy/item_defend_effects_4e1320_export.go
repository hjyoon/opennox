package legacy

/*
#include "item_defend_effects_4e1320.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

//export nox_xxx_itemApplyDefendEffect2_4E1320
func nox_xxx_itemApplyDefendEffect2_4E1320(targetp, sourcep, weaponp *C.nox_object_t, damagep *C.int32_t, typ C.int32_t) C.int {
	return C.int(Nox_xxx_itemApplyDefendEffect2_4E1320(
		asObjectS((*nox_object_t)(targetp)), asObjectS((*nox_object_t)(sourcep)), asObjectS((*nox_object_t)(weaponp)),
		(*int32)(unsafe.Pointer(damagep)), object.DamageType(typ),
	))
}
