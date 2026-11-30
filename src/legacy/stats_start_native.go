package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "stats_end_native.h"

*/
import "C"

import (
	"encoding/binary"
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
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
func sub_426060() {
	Set_dword_5d4594_608316(0)
	statsStartStamp = uint32(time.Now().Unix())
	port := sub_5545A0()
	sub_4282D0(sub_554230(), C.int(port))
	if noxflags.HasGame(noxflags.GameModeQuest) {
		settings := (*[44]byte)(sub_416640())
		game := (*[54]byte)(unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0)))
		header := questStatsHeader()
		binary.NativeEndian.PutUint16(header, uint16(sub_40A770()))
		binary.NativeEndian.PutUint32(header[4:], binary.NativeEndian.Uint32(settings[40:]))
		binary.NativeEndian.PutUint32(header[8:], uint32(sub_4200E0()))
		header[16] = byte(bool2int(game[53]&0xc0 != 0))
		binary.NativeEndian.PutUint32(header[12:], 5)
		statsCopyStringField(header[280:296], game[9:24])
		statsCopyStringField(header[24:33], game[:8])
		nox_stats_quest_columns_clear_native()
		return
	}
	if !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	for player := nox_common_playerInfoGetFirst_416EA0(); player != nil; player = nox_common_playerInfoGetNext_416EE0(player) {
		player.field_4648 = -1
	}
	if host := nox_common_playerInfoFromNum_417090(31); host != nil {
		sub_425F10(host)
	}
	for player := nox_common_playerInfoGetFirst_416EA0(); player != nil; player = nox_common_playerInfoGetNext_416EE0(player) {
		if player.playerInd != 31 {
			sub_425F10(player)
		}
	}
	sub_426150()
	nox_stats_session_report_native(0)
	*memmap.PtrUint16(0x5D4594, 599482) = 0
}
