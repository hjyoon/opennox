package legacy

/*
#include "player_incoming_quest_4ddf60.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func playerIncomingQuestCEntry4DDF60(unit *server.Object) {
	C.nox_xxx_playerIncomingQuest_native_4DDF60(asObjectC(unit))
}

//export nox_xxx_playerIncomingQuest_native_4DDF60
func nox_xxx_playerIncomingQuest_native_4DDF60(unit *C.nox_object_t) {
	playerIncomingQuest4DDF60(asObjectS((*nox_object_t)(unit)))
}
