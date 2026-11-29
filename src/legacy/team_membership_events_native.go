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
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_teamRenameMB_418CD0
func nox_xxx_teamRenameMB_418CD0(team *C.nox_team_t, name *C.wchar2_t) {
	if team == nil || name == nil {
		return
	}
	C.sub_457010(team, name)
	team.field_68 = 0

	var units [22]C.wchar2_t
	n := 0
	for ; n < len(units)-1; n++ {
		value := *(*C.wchar2_t)(unsafe.Add(unsafe.Pointer(name), uintptr(n)*unsafe.Sizeof(*name)))
		if value == 0 {
			break
		}
		units[n] = value
	}
	if noxflags.HasGame(noxflags.GameHost) {
		packet := [46]byte{byte(netmsg.MSG_TEAM_MSG), 4}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.field_57))
		for i, unit := range units[:min(n, (len(packet)-6)/2)] {
			binary.LittleEndian.PutUint16(packet[6+2*i:], uint16(unit))
		}
		sendTeamMembershipPacket(packet[:])
	}
	copy(team.name[:], units[:n+1])
}

//export sub_418D80
func sub_418D80(team *C.nox_team_t) {
	Sub_418D80(asTeam(team))
}

//export sub_418E40
func sub_418E40(team *C.nox_team_t, value *C.nox_object_team_t) *C.nox_object_team_t {
	Sub_418E40(asTeam(team), (*server.ObjectTeam)(unsafe.Pointer(value)))
	return value
}

//export nox_xxx_netChangeTeamID_419090
func nox_xxx_netChangeTeamID_419090(team *C.nox_team_t, lessons C.int) {
	if team == nil {
		return
	}
	team.lessons = lessons
	if noxflags.HasGame(noxflags.GameHost) {
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 8}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.field_57))
		binary.LittleEndian.PutUint32(packet[6:], uint32(lessons))
		sendTeamMembershipPacket(packet[:])
	}
}

//export nox_xxx_netChangeTeamMb_419570
func nox_xxx_netChangeTeamMb_419570(value *C.nox_object_team_t, netCode C.int) {
	Nox_xxx_netChangeTeamMb_419570((*server.ObjectTeam)(unsafe.Pointer(value)), uint32(netCode))
}

//export sub_4196D0
func sub_4196D0(member, team unsafe.Pointer, netCode, flags C.int) C.int {
	return C.int(changeTeam4196D0((*server.ObjectTeam)(member), (*server.Team)(team), uint32(netCode), int32(flags)))
}

func requestTeamChange(team *C.nox_team_t, value *C.nox_object_team_t, netCode C.short, operation byte) C.char {
	if team == nil || value == nil {
		return 0
	}
	if value.id == team.field_57 {
		return C.char(team.field_57)
	}
	packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), operation}
	binary.LittleEndian.PutUint32(packet[2:], uint32(team.field_57))
	binary.LittleEndian.PutUint16(packet[6:], uint16(netCode))
	return C.char(nox_xxx_netClientSend2_4E53C0(31, C.nox_important_payload_t(unsafe.Pointer(&packet[0])), C.int(len(packet)), nil, 1))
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
func nox_xxx_countObserverPlayers_425BF0() C.int {
	if !noxflags.HasGame(noxflags.GameFlag16) {
		return 0
	}
	players := &GetServer().S().Players
	var count C.int
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.Field3680&1 != 0 && player.Field3680&0x20 == 0 && player.PlayerInd != 31 {
			count++
		}
	}
	return count
}
