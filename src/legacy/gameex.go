package legacy

/*
#include "defs.h"
#include "common__system__team.h"
#include "client__gui__window.h"
int sub_4BDFD0(void);
int sub_4BE610(void);
int  modifyWndInputHandler(int a1, int a2, int a3, int a4);
int  nox_xxx_clientUpdateButtonRow_45E110(int a1);
nox_object_team_t* nox_xxx_objGetTeamByNetCode_418C80(int a1);
void  nox_xxx_printCentered_445490(wchar2_t* a1);
*/
import "C"
import (
	"unsafe"
)

func Sub_4BDFD0() {
	C.sub_4BDFD0()
}
func Sub_4BE610() {
	C.sub_4BE610()
}

// GameEx's optional name messages compare the low bytes of the approved UTF-16 name.
func gameExPlayerNameMatches(query *byte, name []C.wchar2_t) bool {
	for i, unit := range name {
		got := *(*byte)(unsafe.Add(unsafe.Pointer(query), i))
		if got != byte(unit) {
			return false
		}
		if got == 0 {
			return true
		}
	}
	return *(*byte)(unsafe.Add(unsafe.Pointer(query), len(name))) == 0
}

func PlayerInfoStructParser_0(record unsafe.Pointer) int {
	return PlayerInfoStructParser_1(record, nil)
}

func PlayerInfoStructParser_1(record unsafe.Pointer, teamOut *unsafe.Pointer) int {
	if record == nil || uintptr(record) == ^uintptr(1) {
		return 0
	}
	name := (*byte)(unsafe.Add(record, 2))
	for player := nox_common_playerInfoGetFirst_416EA0(); player != nil; player = nox_common_playerInfoGetNext_416EE0(player) {
		if !gameExPlayerNameMatches(name, player.name_final[:]) {
			continue
		}
		team := nox_xxx_objGetTeamByNetCode_418C80(C.int(player.netCode))
		if team == nil {
			return 0
		}
		if teamOut != nil {
			*teamOut = unsafe.Pointer(team)
		}
		result := unsafe.Slice((*byte)(record), 2)
		result[1] = byte(team.id)
		result[0] = byte(asPlayerS(player).PlayerClass())
		return 1
	}
	return 0
}
