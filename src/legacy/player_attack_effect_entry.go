package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import "unsafe"

//export nox_xxx_playerPreAttackEffects_538290
func nox_xxx_playerPreAttackEffects_538290(target, owner, weapon *nox_object_t, attack unsafe.Pointer) C.int {
	return C.int(GetServer().S().PlayerPreAttackEffects538290(asObjectS(target), asObjectS(owner), asObjectS(weapon), attack))
}

//export nox_xxx_itemApplyAttackEffect_538840
func nox_xxx_itemApplyAttackEffect_538840(weapon, owner *nox_object_t, attack unsafe.Pointer) C.int {
	return C.int(GetServer().S().ItemApplyAttackEffect538840(asObjectS(weapon), asObjectS(owner), attack))
}
