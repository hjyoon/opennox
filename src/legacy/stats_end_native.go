package legacy

/*
#include <stdlib.h>
#include "stats_end_native.h"

*/
import "C"

//export nox_stats_quest_end_native
func nox_stats_quest_end_native() C.int { return C.int(finishQuestStatsReport()) }
