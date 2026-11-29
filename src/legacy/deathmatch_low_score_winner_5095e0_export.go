package legacy

/*
#include <stdint.h>
#include "GAME3_2.h"
#include "deathmatch_low_score_winner_5095e0.h"
*/
import "C"

func deathmatchLowScoreWinnerExportCall5095E0() int32 {
	return int32(C.sub_5095E0())
}

//export sub_5095E0
func sub_5095E0() C.int32_t {
	return C.int32_t(deathmatchLowScoreWinnerCall5095E0())
}
