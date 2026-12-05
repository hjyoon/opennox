package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "stats_end_native.h"

*/
import "C"

import (
	"unsafe"
)

var (
	_ [C.sizeof_nox_stats_quest_columns_native - unsafe.Sizeof(questStatsColumnStorage{})]byte
	_ [unsafe.Sizeof(questStatsColumnStorage{}) - C.sizeof_nox_stats_quest_columns_native]byte
	_ [unsafe.Offsetof(questStatsColumnStorage{}.scores) - unsafe.Offsetof(C.nox_stats_quest_columns_native{}.scores)]byte
	_ [unsafe.Offsetof(C.nox_stats_quest_columns_native{}.scores) - unsafe.Offsetof(questStatsColumnStorage{}.scores)]byte
)

//export nox_stats_quest_columns_native_get
func nox_stats_quest_columns_native_get() *C.nox_stats_quest_columns_native {
	return (*C.nox_stats_quest_columns_native)(unsafe.Pointer(questStatsColumns))
}

//export nox_stats_quest_columns_clear_native
func nox_stats_quest_columns_clear_native() unsafe.Pointer { return clearQuestStatsColumns() }

//export sub_426060
func sub_426060() { BeginGameStats_426060() }
