package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "stats_end_native.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type questStatsColumnStorage struct {
	names   **byte
	ips     *uint32
	classes *uint8
	scores  [8]*uint32
}

var (
	questStatsColumns, _ = alloc.New(questStatsColumnStorage{})
	questStatsNameCount  int

	_ [C.sizeof_nox_stats_quest_columns_native - unsafe.Sizeof(questStatsColumnStorage{})]byte
	_ [unsafe.Sizeof(questStatsColumnStorage{}) - C.sizeof_nox_stats_quest_columns_native]byte
	_ [unsafe.Offsetof(questStatsColumnStorage{}.scores) - unsafe.Offsetof(C.nox_stats_quest_columns_native{}.scores)]byte
	_ [unsafe.Offsetof(C.nox_stats_quest_columns_native{}.scores) - unsafe.Offsetof(questStatsColumnStorage{}.scores)]byte
)

func resetNativeQuestStatsColumns() { clearQuestStatsColumns() }

func clearQuestStatsColumns() unsafe.Pointer {
	columns := questStatsColumns
	if columns.names != nil {
		names := unsafe.Slice(columns.names, questStatsNameCount)
		for i, name := range names {
			alloc.FreeWithCRT(unsafe.Pointer(name))
			names[i] = nil
		}
		alloc.FreeWithCRT(unsafe.Pointer(columns.names))
		columns.names = nil
	}
	questStatsNameCount = 0
	alloc.FreeWithCRT(unsafe.Pointer(columns.ips))
	alloc.FreeWithCRT(unsafe.Pointer(columns.classes))
	columns.ips, columns.classes = nil, nil
	lastScoreColumn := unsafe.Pointer(columns.scores[7])
	for i, score := range columns.scores {
		alloc.FreeWithCRT(unsafe.Pointer(score))
		columns.scores[i] = nil
	}
	return lastScoreColumn
}

// The legacy ABI still exposes an owned copy of each column.
func storeNativeQuestStatsColumns(players []questStatsPlayer) {
	columns := questStatsColumns
	count := len(players)
	questStatsNameCount = count
	columns.names = (**byte)(alloc.CallocC(uintptr(count), unsafe.Sizeof((*byte)(nil))))
	names := unsafe.Slice(columns.names, count)
	// The stored player name can occupy the full fixed-width field.
	const nameSize = len(server.Player{}.WOLLoginNameBuf) + 1
	for i := range names {
		names[i] = (*byte)(alloc.CallocC(uintptr(nameSize), 1))
	}
	columns.ips = (*uint32)(alloc.CallocC(uintptr(count), 4))
	columns.classes = (*uint8)(alloc.CallocC(uintptr(count), 1))
	var scores [8][]uint32
	for i := range columns.scores {
		columns.scores[i] = (*uint32)(alloc.CallocC(uintptr(count), 4))
		scores[i] = unsafe.Slice(columns.scores[i], count)
	}
	ips, classes := unsafe.Slice(columns.ips, count), unsafe.Slice(columns.classes, count)
	for i, player := range players {
		copy(unsafe.Slice(names[i], nameSize), player.login)
		ips[i], classes[i] = player.ip, player.class
		for column, value := range player.stats {
			scores[column][i] = value
		}
	}
}

//export nox_stats_quest_columns_native_get
func nox_stats_quest_columns_native_get() *C.nox_stats_quest_columns_native {
	return (*C.nox_stats_quest_columns_native)(unsafe.Pointer(questStatsColumns))
}

//export nox_stats_quest_columns_clear_native
func nox_stats_quest_columns_clear_native() unsafe.Pointer { return clearQuestStatsColumns() }

//export sub_426060
func sub_426060() { BeginGameStats_426060() }
