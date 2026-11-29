package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_lightngEffect_4E06F0
func nox_xxx_lightngEffect_4E06F0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, context unsafe.Pointer) {
	modifierLightning4E06F0((*server.ModifierEff)(effect), asObjectS(weapon), asObjectS(owner), asObjectS(target), modifierResourceServices)
}

//export nox_xxx_drainMEffect_4E0740
func nox_xxx_drainMEffect_4E0740(effect unsafe.Pointer, weapon, owner, target *nox_object_t, damage *C.int32_t) {
	modifierDrainMana4E0740((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target), (*int32)(unsafe.Pointer(damage)), modifierResourceServices)
}

//export nox_xxx_vampirismEffect_4E07C0
func nox_xxx_vampirismEffect_4E07C0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, damage *C.int32_t) {
	modifierVampirism4E07C0((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target), (*int32)(unsafe.Pointer(damage)), modifierResourceServices)
}

//export nox_xxx_sympathyEffect_4E08E0
func nox_xxx_sympathyEffect_4E08E0(effect unsafe.Pointer, weapon, owner, target *nox_object_t, damage *C.int32_t) {
	modifierSympathy4E08E0((*server.ModifierEff)(effect), asObjectS(owner), asObjectS(target), (*int32)(unsafe.Pointer(damage)), modifierResourceServices)
}
