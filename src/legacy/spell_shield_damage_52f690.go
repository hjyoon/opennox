package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

//export nox_xxx_netSendShieldFx_523670
func nox_xxx_netSendShieldFx_523670(target *nox_object_t, sourcePos *C.float2) C.int {
	GetServer().S().SendShieldFX523670(asObjectS(target), (*types.Pointf)(unsafe.Pointer(sourcePos)))
	return 0
}

//export nox_xxx_unitShield_52F690
func nox_xxx_unitShield_52F690(target *nox_object_t, amount C.int32_t) {
	spellShieldDamageNative52F690(GetServer().S(), asObjectS(target), int32(amount))
}

//export nox_xxx_unitShieldReduceDamage_52F710
func nox_xxx_unitShieldReduceDamage_52F710(target *nox_object_t, damage *C.int32_t, typ C.int, source *nox_object_t) {
	if target == nil || damage == nil {
		return
	}
	spellShieldReduceDamageNative52F710(GetServer().S(), asObjectS(target), (*int32)(damage),
		object.DamageType(typ), asObjectS(source))
}
