package legacy

/*
#include "GAME4_3.h"
*/
import "C"

//export sub_539FB0
func sub_539FB0(owner *nox_object_t) C.int {
	return C.int(equipFirstInventoryWeapon(asObjectS(owner), func(flags uint32) bool { return flags == 128 }))
}

//export nox_xxx_playerTryReloadQuiver_539FF0
func nox_xxx_playerTryReloadQuiver_539FF0(owner *nox_object_t) C.int {
	return C.int(equipFirstInventoryWeapon(asObjectS(owner), func(flags uint32) bool { return flags == 2 }))
}

//export sub_53A680
func sub_53A680(owner *nox_object_t) C.int {
	return C.int(equipFirstInventoryWeapon(asObjectS(owner), func(flags uint32) bool { return flags&0xC != 0 }))
}

//export sub_53A6C0
func sub_53A6C0(owner, item *nox_object_t) {
	Nox_xxx_pickupWeaponAudio_53A6C0(asObjectS(owner), asObjectS(item))
}

//export sub_53E2D0
func sub_53E2D0(item *nox_object_t) C.int {
	return C.int(bool2int(armorAutoDropAllowed53E2D0(asObjectS(item))))
}
