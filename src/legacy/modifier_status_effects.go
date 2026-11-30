package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_stunEffect_4E04D0
func nox_xxx_stunEffect_4E04D0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, context unsafe.Pointer) {
	applyModifierStatusCast4E04D0((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target),
		0, castStunCall52C2C0, reportModifierStatus4E04D0)
}

//export nox_xxx_confuseEffect_4E0670
func nox_xxx_confuseEffect_4E0670(effect unsafe.Pointer, weapon, owner, target *nox_object_t, context unsafe.Pointer) {
	applyModifierStatusCast4E04D0((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target),
		1, castConfuseCall52C1E0, reportModifierStatus4E04D0)
}

//export nox_xxx_recoilEffect_4E0640
func nox_xxx_recoilEffect_4E0640(effect unsafe.Pointer, weapon, owner, target *nox_object_t, context unsafe.Pointer) {
	applyModifierRecoil4E0640((*server.ModifierEff)(effect), asObjectS(weapon), asObjectS(owner), asObjectS(target), context)
}

//export nox_xxx_poisonEffect_4E0850
func nox_xxx_poisonEffect_4E0850(effect unsafe.Pointer, weapon, owner, target *nox_object_t, context unsafe.Pointer) {
	applyModifierPoison4E0850((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target),
		modifierPoisonFacing4E0850, Nox_xxx_activatePoison_4EE7E0, reportModifierStatus4E04D0)
}
