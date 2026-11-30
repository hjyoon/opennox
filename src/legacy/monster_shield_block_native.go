package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import "unsafe"

//export nox_xxx_monsterTestBlockShield_533E70
func nox_xxx_monsterTestBlockShield_533E70(unit *nox_object_t) C.int {
	return C.int(monsterTestBlockShield533E70(asObjectS(unit)))
}

//export sub_533EB0
func sub_533EB0(missile *nox_object_t, unit unsafe.Pointer) {
	considerShieldBlockMissile533EB0(asObjectS((*nox_object_t)(unit)), asObjectS(missile))
}
