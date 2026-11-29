package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "player_try_equip_4f2f70.h"
*/
import "C"

//export nox_xxx_playerDequipWeapon_53A140
func nox_xxx_playerDequipWeapon_53A140(owner, item *nox_object_t, report, broadcast C.int) C.int {
	return C.int(playerDequipWeapon53A140(asObjectS(owner), asObjectS(item), int32(report), int32(broadcast)))
}

//export nox_xxx_playerEquipWeapon_53A420
func nox_xxx_playerEquipWeapon_53A420(owner, item *nox_object_t, report, playSound C.int) C.int {
	return C.int(playerEquipWeapon53A420(asObjectS(owner), asObjectS(item), int32(report), playSound != 0))
}
