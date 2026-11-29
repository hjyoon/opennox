package legacy

/*
#include "GAME3_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func legacyItemDurabilityDefend4E1560(
	fnc unsafe.Pointer,
	effect *server.ModifierEff,
	item, owner, effective, source *server.Object,
	value *float32,
) {
	ccall.CallVoidPtr6(
		fnc,
		effect.C(),
		item.CObj(),
		owner.CObj(),
		effective.CObj(),
		source.CObj(),
		unsafe.Pointer(value),
	)
}

func legacyItemDurabilityDefendSupported4E1560() bool {
	return unsafe.Sizeof(uintptr(0)) == 4
}

//export nox_xxx_playerDamageWeapon_4E1560
func nox_xxx_playerDamageWeapon_4E1560(
	itemp, ownerp, sourcep, effectivep *nox_object_t,
	amount C.float,
	typ C.int,
) {
	playerDamageWeaponNative4E1560(
		asObjectS(itemp), asObjectS(ownerp), asObjectS(sourcep), asObjectS(effectivep),
		float32(amount), object.DamageType(typ),
	)
}

//export nox_xxx_equipDamage_4E16D0
func nox_xxx_equipDamage_4E16D0(
	itemp, ownerp, sourcep, effectivep *nox_object_t,
	amount C.float,
	typ C.int,
) {
	equipDamageNative4E16D0(
		asObjectS(itemp), asObjectS(ownerp), asObjectS(sourcep), asObjectS(effectivep),
		float32(amount), object.DamageType(typ),
	)
}

func playerDamageWeaponEntry4E1560(
	item, owner, source, effective *server.Object,
	amount float32,
	typ object.DamageType,
) {
	C.nox_xxx_playerDamageWeapon_4E1560(
		asObjectC(item), asObjectC(owner), asObjectC(source), asObjectC(effective),
		C.float(amount), C.int(typ),
	)
}
