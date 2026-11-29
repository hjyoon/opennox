package legacy

/*
#include "player_try_equip_4f2f70.h"
#include "GAME4_3.h"
*/
import "C"

//export nox_xxx_playerTryEquip_4F2F70
func nox_xxx_playerTryEquip_4F2F70(
	owner, item *C.nox_object_t,
) C.int32_t {
	return C.int32_t(playerTryEquipCall4F2F70(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
	))
}
