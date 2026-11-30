package legacy

/*
#include "GAME4_3.h"
*/
import "C"

//export nox_xxx_mobActionFight_531EC0
func nox_xxx_mobActionFight_531EC0(unit *nox_object_t) C.char {
	return C.char(GetServer().S().MonsterActionFightResult531EC0(asObjectS(unit), monsterFightActionRuntime531EC0()))
}
