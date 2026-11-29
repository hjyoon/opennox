package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import "github.com/opennox/libs/object"

//export sub_4E2220
func sub_4E2220(target *nox_object_t) C.double {
	return C.double(playerDamageRawElectricArmorScale4E2220(asObjectS(target)))
}

//export sub_4E22A0
func sub_4E22A0(target, source, weapon *nox_object_t, mask C.uint32_t, amount C.float, typ C.int) C.int {
	return C.int(bool2int(playerBlockWearNative4E22A0(asObjectS(target), asObjectS(source), asObjectS(weapon),
		uint32(mask), float32(amount), object.DamageType(typ), false)))
}

//export sub_4E2330
func sub_4E2330(target, source, weapon *nox_object_t, mask C.uint32_t, amount C.float, typ C.int) C.int {
	return C.int(bool2int(playerBlockWearNative4E22A0(asObjectS(target), asObjectS(source), asObjectS(weapon),
		uint32(mask), float32(amount), object.DamageType(typ), true)))
}
