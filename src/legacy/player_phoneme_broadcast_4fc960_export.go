package legacy

/*
#include <stdint.h>

#include "player_phoneme_broadcast_4fc960.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func playerPhonemeBroadcastExportCall4FC960(source *server.Object, phoneme int8) int32 {
	return int32(C.sub_4FC960(asObjectC(source), C.int8_t(phoneme)))
}

//export sub_4FC960
func sub_4FC960(source *C.nox_object_t, phoneme C.int8_t) C.int32_t {
	return C.int32_t(GetServer().PlayerPhonemeBroadcast4FC960(
		asObjectS((*nox_object_t)(source)),
		int8(phoneme),
	))
}
