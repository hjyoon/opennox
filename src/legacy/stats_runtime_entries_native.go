package legacy

/*
#include "GAME1_1.h"
#include "stats_start_native.h"
#include "stats_end_native.h"

*/
import "C"

import ()

//export sub_425E90
func sub_425E90(player *C.nox_playerInfo, value C.char) C.int {
	return C.int(updateStatsPlayerByte(asPlayerS(player), byte(value), statsDisconnectReasonOffset_666DE5))
}

//export sub_425ED0
func sub_425ED0(player *C.nox_playerInfo, participation C.char) C.int {
	return C.int(updateStatsPlayerByte(asPlayerS(player), byte(participation), statsParticipationOffset_666DEC))
}

//export sub_425F10
func sub_425F10(raw *C.nox_playerInfo) { statsTrackPlayer425F10(asPlayerS(raw)) }

//export sub_426150
func sub_426150() { fillSessionStatsHeader_426150() }

//export sub_4264D0
func sub_4264D0() C.int { return C.int(finishGameStats_4264D0()) }
