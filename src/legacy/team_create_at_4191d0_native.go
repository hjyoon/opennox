package legacy

/*
#include "common__system__team.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_createAtImpl_4191D0
func nox_xxx_createAtImpl_4191D0(teamID C.uchar, value *C.nox_object_team_t, active, code, flags C.int) {
	createTeamAt4191D0(server.TeamID(teamID), (*server.ObjectTeam)(unsafe.Pointer(value)), int32(active), uint32(code), int32(flags))
}
