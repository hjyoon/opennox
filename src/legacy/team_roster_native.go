package legacy

/*
#include "GAME1_1.h"
#include "GAME3_2.h"
*/
import "C"

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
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
func sub_418830(team *nox_team_t, id C.int) {
	if team != nil {
		asTeam(team).SetInd60(uint32(id))
	}
}

//export sub_4189D0
func sub_4189D0() *nox_team_t {
	world := GetServer().S()
	minimum := 32
	var selected *server.Team
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		count := countTeamPlayers418BC0(world, team)
		if count < minimum {
			minimum = count
			selected = team
		}
	}
	return (*nox_team_t)(selected.C())
}

//export sub_418A10
func sub_418A10() *nox_team_t {
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		if team.Ind60() == 0 {
			return (*nox_team_t)(team.C())
		}
	}
	return (*nox_team_t)(world.Teams.Create(0).C())
}

//export sub_418A40
func sub_418A40(name *wchar2_t) *nox_team_t {
	if name == nil {
		return nil
	}
	teams := &GetServer().S().Teams
	for team := teams.First(); team != nil; team = teams.Next(team) {
		record := (*nox_team_t)(team.C())
		if C._nox_wcsicmp(&record.name[0], name) == 0 {
			return record
		}
	}
	return nil
}

//export sub_418A80
func sub_418A80(color C.int) *nox_team_t {
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		if C.int(team.ColorInd) == color {
			return (*nox_team_t)(team.C())
		}
	}
	return nil
}

//export sub_4190F0
func sub_4190F0(name *wchar2_t) C.int {
	return C.int(bool2int(sub_418A40(name) != nil))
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
func sub_4197C0(name *C.wchar2_t, recipient C.int) {
	if name != nil {
		sendTeamDescriptor4197C0((*server.Team)(unsafe.Pointer(name)), int32(recipient))
	}
}

func sendTeamMember4198A0(world *server.Server, member *server.ObjectTeam, recipient C.int, code uint32) {
	if object := world.ObjectFromNetCode4ECCB0(code); object != nil {
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 1}
		binary.LittleEndian.PutUint32(packet[2:6], uint32(member.ID))
		binary.LittleEndian.PutUint16(packet[6:8], uint16(code))
		binary.LittleEndian.PutUint16(packet[8:10], object.TypeInd)
		sendImportantPacketBytes(recipient, packet[:], true, true)
	}
}

//export sub_4198A0
func sub_4198A0(member *C.nox_object_team_t, recipient, code C.int) {
	if member != nil {
		sendTeamMember4198A0(GetServer().S(), (*server.ObjectTeam)(unsafe.Pointer(member)), recipient, uint32(code))
	}
}

//export sub_4DF2E0
func sub_4DF2E0(recipient C.int) {
	if recipient == server.HostPlayerIndex {
		return
	}
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		sendTeamDescriptor4197C0(team, int32(recipient))
		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			if world.Teams.ContainsObject(&unit.TeamVal, team.ID()) {
				sendTeamMember4198A0(world, &unit.TeamVal, recipient, unit.NetCode)
			}
		}
	}
}
