package legacy

/*
#include "quest_win_screen_450770.h"
#include "GAME2.h"
*/
import "C"

import "unsafe"

var _ [C.sizeof_nox_quest_stats_row_450770]byte = questWinRowBytes450770{}

func questWinCompareC450960(a, b *questWinRow450770) int32 {
	return int32(C.sub_450960(unsafe.Pointer(a), unsafe.Pointer(b)))
}

func questWinRowCSize450770() uintptr { return C.sizeof_nox_quest_stats_row_450770 }
