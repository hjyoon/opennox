package legacy

/*
#include "GAME1.h"
#include "match_state_5096f0.h"
#include "quest_map_buffer_4e8e50.h"
*/
import "C"

func handleMatchTimerExpiryExportCall_5096F0() int32 {
	return int32(C.sub_5096F0())
}

func deathmatchHighScoreWinnerExportCall5098A0() int32 {
	return int32(C.sub_5098A0())
}

func teamHighScoreWinnerExportCall5099B0() int32 {
	return int32(C.sub_5099B0())
}

//export sub_5096F0
func sub_5096F0() C.int32_t {
	return C.int32_t(handleMatchTimerExpiryCall_5096F0())
}

//export sub_5098A0
func sub_5098A0() C.int32_t {
	return C.int32_t(deathmatchHighScoreWinnerCall5098A0())
}

//export sub_5099B0
func sub_5099B0() C.int32_t {
	return C.int32_t(teamHighScoreWinnerCall5099B0())
}
