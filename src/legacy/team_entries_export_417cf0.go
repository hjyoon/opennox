package legacy

/*
#include "GAME1.h"
#include "common__system__team.h"
*/
import "C"
import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

//export sub_417CF0
func sub_417CF0() C.int { return C.int(removeActiveTeams_417CF0()) }

//export sub_417DC0
func sub_417DC0() C.int { return C.int(mapFlagObjectCount_417DC0()) }

//export sub_417DE0
func sub_417DE0() C.char { return C.char(registeredTeamCount_417DE0()) }

//export sub_418390
func sub_418390() C.int { return C.int(enableTeamAutoAssign_418390()) }

//export sub_4183C0
func sub_4183C0() C.int { return C.int(assignPlayersToNearestChatTeam_4183C0()) }

//export sub_4184D0
func sub_4184D0(team *C.nox_team_t) { sendTeamDescriptor_4184D0((*server.Team)(unsafe.Pointer(team))) }
