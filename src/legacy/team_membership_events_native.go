package legacy

/*
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME3_3.h"
#include "client__gui__servopts__playrlst.h"
#include "common__system__team.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_teamRenameMB_418CD0
func nox_xxx_teamRenameMB_418CD0(team *C.nox_team_t, name *C.wchar2_t) {
	renameServerRosterTeam_418CD0(asTeam(team), (*uint16)(unsafe.Pointer(name)))
}

//export sub_418D80
func sub_418D80(team *C.nox_team_t) {
	ClearTeamPlayerMemberships_418D80(asTeam(team))
}

//export sub_418E40
func sub_418E40(team *C.nox_team_t, value *C.nox_object_team_t) *C.nox_object_team_t {
	DetachTeamMember_418E40(asTeam(team), (*server.ObjectTeam)(unsafe.Pointer(value)))
	return value
}

//export nox_xxx_netChangeTeamID_419090
func nox_xxx_netChangeTeamID_419090(team *C.nox_team_t, score C.int) {
	applyTeamScore_419090(asTeam(team), int32(score))
}

//export nox_xxx_netChangeTeamMb_419570
func nox_xxx_netChangeTeamMb_419570(value *C.nox_object_team_t, netCode C.int) {
	RemoveObjectTeamMembership_419570((*server.ObjectTeam)(unsafe.Pointer(value)), uint32(netCode))
}

//export sub_4196D0
func sub_4196D0(member, team unsafe.Pointer, netCode, flags C.int) C.int {
	return C.int(changeTeamMembership_4196D0((*server.ObjectTeam)(member), (*server.Team)(team), uint32(netCode), int32(flags)))
}

func requestTeamChange(team *C.nox_team_t, value *C.nox_object_team_t, netCode C.short, operation byte) C.char {
	return C.char(requestRosterTeamChange(asTeam(team), (*server.ObjectTeam)(unsafe.Pointer(value)), uint16(netCode), operation))
}

//export sub_419900
func sub_419900(team *C.nox_team_t, value *C.nox_object_team_t, netCode C.short) C.char {
	return requestTeamChange(team, value, netCode, 10)
}

//export sub_419960
func sub_419960(team *C.nox_team_t, value *C.nox_object_team_t, netCode C.short) C.char {
	return requestTeamChange(team, value, netCode, 11)
}

//export nox_xxx_countObserverPlayers_425BF0
func nox_xxx_countObserverPlayers_425BF0() C.int { return C.int(Nox_xxx_countObserverPlayers_425BF0()) }
