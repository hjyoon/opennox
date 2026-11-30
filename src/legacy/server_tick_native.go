package legacy

/*
#include "server__system__server.h"
#include "common__system__team.h"
#include "cgo_const.h"
#include "noxstring.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_getSomeMapName_4D0CF0
func nox_xxx_getSomeMapName_4D0CF0() *C.char { return (*C.char)(unsafe.Pointer(nextMapCycleName())) }

//export sub_4D10F0
func sub_4D10F0(name *C.char) {
	recordQuestMapUse((*byte)(unsafe.Pointer(name)))
}

//export sub_4D2160
func sub_4D2160() {
	playerCount := nox_common_playerInfoCount_416F40()
	for team := nox_server_teamFirst_418B10(); team != nil; team = nox_server_teamNext_418B60(team) {
		if asObjectS(nox_server_teamGetFlagObject_4180D0(team)).InvHolder != nil || sub_418BC0(team) == 0 {
			continue
		}
		for {
			index := nox_common_randomInt_415FA0(0, playerCount-1)
			player := nox_common_playerInfoGetFirst_416EA0()
			for player != nil && index != 0 {
				index--
				player = nox_common_playerInfoGetNext_416EE0(player)
			}
			unit := asObjectS(player.playerUnit)
			if unit == nil || nox_xxx_teamCompare2_419180((*C.nox_object_team_t)(unit.TeamVal.C()), team.field_57) == 0 {
				continue
			}
			crown := nox_server_teamGetFlagObject_4180D0(team)
			sub_4F3400(player.playerUnit, crown, 1, 1)
			break
		}
	}
}

//export sub_4D22B0
func sub_4D22B0() { Sub_4D22B0() }

//export sub_4E4170
func sub_4E4170() {
	Sub_4E4170()
}

//export sub_500510
func sub_500510(name *C.nox_cgo_const_char) {
	if name != nil {
		Sub_500510(GoString((*C.char)(name)))
	}
}

//export sub_51A920
func sub_51A920(value C.int) C.int {
	Sub_51A920(int(value))
	return value
}

//export nox_xxx_updateUnits_51B100_D
func nox_xxx_updateUnits_51B100_D() { Nox_xxx_updateUnits_51B100_D() }
