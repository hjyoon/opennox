package legacy

/*
#include <stdint.h>

#include "server__object__health.h"

*/
import "C"

//export nox_xxx_soloMonsterKillReward_4EE500_obj_health
func nox_xxx_soloMonsterKillReward_4EE500_obj_health(killed *C.nox_object_t) {
	soloMonsterKillRewardCall4EE500(asObjectS((*nox_object_t)(killed)))
}
