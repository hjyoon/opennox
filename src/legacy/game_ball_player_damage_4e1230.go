package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export nox_xxx_gameballOnPlayerDamage_4E1230
func nox_xxx_gameballOnPlayerDamage_4E1230(source, target *nox_object_t, damage C.int) {
	s := GetServer().S()
	s.GameBallOnPlayerDamage4E1230(asObjectS(source), asObjectS(target), int32(damage), gameBallPlayerDamageRuntime4E1230(s))
}
