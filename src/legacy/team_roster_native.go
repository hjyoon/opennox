package legacy

/*
#include "GAME1_1.h"
#include "GAME3_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_418800
func sub_418800(name, source *C.wchar2_t, mode C.int) {
	if name == nil {
		return
	}
	team := (*server.Team)(unsafe.Pointer(name))
	team.SetNameUTF16((*uint16)(unsafe.Pointer(source)), uint32(mode))
}

//export sub_418830
func sub_418830(team *nox_team_t, privateTeamID C.int) {
	if team != nil {
		asTeam(team).SetPrivateTeamID(uint32(privateTeamID))
	}
}

//export sub_4189D0
func sub_4189D0() *nox_team_t {
	return (*nox_team_t)(teamWithFewestPlayers4189D0(GetServer().S()).C())
}

//export sub_418A10
func sub_418A10() *nox_team_t {
	return (*nox_team_t)(teamWithoutPrivateID_418A10(GetServer().S()).C())
}

//export sub_418A40
func sub_418A40(name *wchar2_t) *nox_team_t {
	return (*nox_team_t)(serverRosterTeamByName_418A40((*uint16)(unsafe.Pointer(name))).C())
}

//export sub_418A80
func sub_418A80(color C.int) *nox_team_t {
	return (*nox_team_t)(teamByFlagColor_418A80(int32(color)).C())
}

//export sub_4190F0
func sub_4190F0(name *wchar2_t) C.int {
	return C.int(bool2int(hasServerRosterTeamName_4190F0((*uint16)(unsafe.Pointer(name)))))
}

//export sub_418BC0
func sub_418BC0(team *nox_team_t) C.int {
	if team == nil {
		return 0
	}
	return C.int(countTeamPlayers418BC0(GetServer().S(), asTeam(team)))
}

//export nox_xxx_objGetTeamByNetCode_418C80
func nox_xxx_objGetTeamByNetCode_418C80(code C.int) *C.nox_object_team_t {
	return (*C.nox_object_team_t)(unsafe.Pointer(teamObjectByNetCode418C80(uint32(code))))
}

//export sub_4197C0
func sub_4197C0(teamRecord *C.wchar2_t, recipient C.int) {
	if teamRecord != nil {
		sendTeamDescriptor_4197C0((*server.Team)(unsafe.Pointer(teamRecord)), int32(recipient))
	}
}

//export sub_4198A0
func sub_4198A0(member *C.nox_object_team_t, recipient, objectNetCode C.int) {
	if member != nil {
		sendTeamMemberAnnouncement_4198A0(GetServer().S(), (*server.ObjectTeam)(unsafe.Pointer(member)), int32(recipient), uint32(objectNetCode))
	}
}

//export sub_4DF2E0
func sub_4DF2E0(recipient C.int) { sendJoiningPlayerTeamRoster_4DF2E0(int32(recipient)) }
