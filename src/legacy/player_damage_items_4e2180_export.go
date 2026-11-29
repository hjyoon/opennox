package legacy

/*
#include "GAME1.h"
#include "player_damage_items_4e2180.h"
*/
import "C"

import "github.com/opennox/libs/object"

//export nox_xxx_playerDamageItems_4E2180
func nox_xxx_playerDamageItems_4E2180(target, source, effective *C.nox_object_t, damage, typ C.int32_t) {
	playerDamageItemsNative4E2180(
		asObjectS((*nox_object_t)(target)), asObjectS((*nox_object_t)(source)), asObjectS((*nox_object_t)(effective)),
		int32(damage), object.DamageType(typ),
	)
}
