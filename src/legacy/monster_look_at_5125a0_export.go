package legacy

/*
#include "monster_look_at_5125a0.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

var monsterLookAtCall5125A0 = server.MonsterLookAt5125A0

//export nox_server_monster_look_at_5125a0
func nox_server_monster_look_at_5125a0(unit *C.nox_object_t, direction C.int) C.uintptr_t {
	return C.uintptr_t(monsterLookAtCall5125A0(asObjectS((*nox_object_t)(unit)), int32(direction)))
}
