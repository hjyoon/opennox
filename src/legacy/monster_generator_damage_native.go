package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export nox_xxx_damageMonsterGen_4E27D0
func nox_xxx_damageMonsterGen_4E27D0(unit, source, weapon *C.nox_object_t, damage, typ C.int) C.int {
	return C.int(Nox_xxx_damageMonsterGen_4E27D0(asObjectS((*nox_object_t)(unit)), asObjectS((*nox_object_t)(source)), asObjectS((*nox_object_t)(weapon)), int32(damage), int32(typ)))
}
