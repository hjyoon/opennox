package legacy

/*
#include "common__system__team.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "client__gui__servopts__guiserv.h"
*/
import "C"
import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/server"
)

type nox_team_t = C.nox_team_t

func asTeam(p *nox_team_t) *server.Team {
	if p == nil {
		return nil
	}
	return asTeamP(unsafe.Pointer(p))
}

func asTeamP(p unsafe.Pointer) *server.Team {
	if p == nil {
		return nil
	}
	return (*server.Team)(p)
}

//export nox_server_teamByXxx_418AE0
func nox_server_teamByXxx_418AE0(privateTeamID int32) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.ByPrivateTeamID_418AE0(int(privateTeamID)).C())
}

//export nox_xxx_getTeamByID_418AB0
func nox_xxx_getTeamByID_418AB0(teamID int32) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.ByID(server.TeamID(teamID)).C())
}

//export nox_server_teamSetFlagObject_4180D0
func nox_server_teamSetFlagObject_4180D0(t *nox_team_t, flag *nox_object_t) {
	GetServer().S().Teams.SetTeamFlag(asTeam(t), asObjectS(flag))
}

//export nox_server_teamGetFlagObject_4180D0
func nox_server_teamGetFlagObject_4180D0(t *nox_team_t) *nox_object_t {
	return asObjectC(GetServer().S().Teams.TeamFlag(asTeam(t)))
}

//export nox_server_teamFirst_418B10
func nox_server_teamFirst_418B10() *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.First().C())
}

//export nox_server_teamNext_418B60
func nox_server_teamNext_418B60(t *nox_team_t) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.Next(asTeam(t)).C())
}

//export nox_server_teamTitle_418C20
func nox_server_teamTitle_418C20(colorIndex int32) *wchar2_t {
	return internWStr(GetServer().S().Teams.TeamTitle(server.TeamColor(colorIndex)))
}

//export nox_xxx_teamCreate_4186D0
func nox_xxx_teamCreate_4186D0(teamID C.char) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.Create(server.TeamID(teamID)).C())
}

//export nox_xxx_materialGetTeamColor_418D50
func nox_xxx_materialGetTeamColor_418D50(t *nox_team_t) C.uint {
	c := GetServer().S().Teams.GetTeamColor(asTeam(t))
	return C.uint(noxcolor.ToRGBA5551Color(c).Color32())
}

//export nox_xxx_getTeamCounter_417DD0
func nox_xxx_getTeamCounter_417DD0() C.uchar {
	return C.uchar(GetServer().S().Teams.Count())
}

//export nox_server_team_attach_object_native
func nox_server_team_attach_object_native(value *C.nox_object_team_t, id C.uchar) C.int {
	if value == nil {
		return 0
	}
	// The PE32 caller publishes the team member count later in 004191D0. Keep this
	// export as the link-only half so the 32-bit path retains that ordering.
	tm := GetServer().S().Teams.LinkObject((*server.ObjectTeam)(unsafe.Pointer(value)), server.TeamID(id))
	if tm == nil {
		return 0
	}
	return 1
}

//export nox_xxx_teamCompare2_419180
func nox_xxx_teamCompare2_419180(value *C.nox_object_team_t, id C.uchar) C.int {
	return C.int(Nox_xxx_teamCompare2_419180((*server.ObjectTeam)(unsafe.Pointer(value)), server.TeamID(id)))
}

//export nox_server_team_detach_object_native
func nox_server_team_detach_object_native(value *C.nox_object_team_t) *nox_team_t {
	if value == nil {
		return nil
	}
	tm := GetServer().S().Teams.DetachObject((*server.ObjectTeam)(unsafe.Pointer(value)))
	if tm == nil {
		return nil
	}
	return (*nox_team_t)(tm.C())
}

//export nox_server_teamsResetYyy_417D00
func nox_server_teamsResetYyy_417D00() int32 {
	return int32(GetServer().ResetTeamScores_417D00())
}

//export nox_server_teamsZzz_419030
func nox_server_teamsZzz_419030(notifyReset int32) int32 {
	return int32(GetServer().TeamsRemoveActive(notifyReset != 0))
}

//export sub_418F20
func sub_418F20(team *nox_team_t, notifyClients int32) {
	GetServer().TeamRemove(asTeam(team), notifyClients != 0)
}
