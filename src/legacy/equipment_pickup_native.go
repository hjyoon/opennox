package legacy

/*
#include "GAME1_1.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
*/
import "C"

//export sub_53A720
func sub_53A720(owner, item *nox_object_t, report, equipReport C.int) C.int {
	return C.int(weaponPickup53A720(asObjectS(owner), asObjectS(item), int32(report), int32(equipReport)))
}

//export nox_xxx_pickupArmor_53E7F0
func nox_xxx_pickupArmor_53E7F0(owner, item *nox_object_t, report, equipReport C.int) C.int {
	return C.int(armorPickup53E7F0(asObjectS(owner), asObjectS(item), int32(report), int32(equipReport)))
}
