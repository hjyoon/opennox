package legacy

/*
#include "server__object__die__die.h"
*/
import "C"

//export nox_xxx_dieArmor_54E170_obj_die
func nox_xxx_dieArmor_54E170_obj_die(raw *C.nox_object_t) {
	equipmentArmorDeath(asObjectS(raw))
}

//export nox_xxx_dieWeapon_54E370_obj_die
func nox_xxx_dieWeapon_54E370_obj_die(raw *C.nox_object_t) {
	equipmentWeaponDeath(asObjectS(raw))
}
