package legacy

/*
#include "common__system__team.h"
#include "client__gui__servopts__playrlst.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	teamRosterPrepare = func(team *server.Team) {
		sub_457230((*C.wchar2_t)(unsafe.Pointer(team.NameUTF16())))
	}
	teamRosterSetPlayerTeam = func(code uint32, id server.TeamID) {
		sub_4571A0(C.int(code), C.int(id))
	}
	teamHUDSelectTeam = func(id server.TeamID) {
		if serverSharedWindows.ctf_hud != nil {
			sub_455E70(C.uchar(id))
		}
	}
}

//export nox_xxx_createAtImpl_4191D0
func nox_xxx_createAtImpl_4191D0(teamID C.uchar, value *C.nox_object_team_t, active, code, flags C.int) {
	createTeamAt4191D0(server.TeamID(teamID), (*server.ObjectTeam)(unsafe.Pointer(value)), int32(active), uint32(code), int32(flags))
}
