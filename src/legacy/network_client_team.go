package legacy

import (
	"encoding/binary"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var clientTeamPacketSizes = [...]uint8{
	0: 18, 1: 10, 2: 6, 3: 10, 4: 46, 5: 6, 6: 6, 7: 2, 8: 10, 9: 2, 12: 5,
}

func clientTeamByPacketID(data []byte) *server.Team {
	return GetServer().S().Teams.ByID(server.TeamID(binary.LittleEndian.Uint32(data[2:6])))
}

func clientTeamCreatePacket(data []byte) {
	var name [256]uint16
	count := int(data[15])
	for i := range count {
		name[i] = binary.LittleEndian.Uint16(data[18+2*i : 20+2*i])
	}
	color := data[16]
	if data[17] != 0 {
		title := informTeamTitle(uint32(color))
		formatWideStringArgs(name[:], title, nil, nil)
	}
	team := clientTeamByPacketID(data)
	if team == nil {
		team = GetServer().S().Teams.Create(server.TeamID(data[2]))
		if team == nil {
			return
		}
	}
	team.SetNameUTF16(&name[0], 0)
	team.SetPrivateTeamID(binary.LittleEndian.Uint32(data[6:10]))
	setTeamLessons(team, int32(binary.LittleEndian.Uint32(data[10:14])))
	team.SetDefaultIndex(color)
	addServerRosterTeam_457230(&name[0])
	if data[14]&1 == 0 {
		return
	}
	code := uint32(ClientPlayerNetCode())
	member := teamObjectByNetCode418C80(code)
	if member == nil {
		return
	}
	if noxflags.HasGame(noxflags.GameHost) {
		createTeamAt4191D0(team.IDVal, member, 1, code, 1)
	} else {
		requestRosterTeamChange(team, member, uint16(code), 10)
	}
}

func clientTeamAddMemberPacket(data []byte) {
	rawCode := binary.LittleEndian.Uint16(data[6:8])
	drawable := GetClient().Cli().Objs.ByNetCode(rawCode)
	if drawable == nil {
		id := binary.LittleEndian.Uint16(data[8:10])
		drawable = GetClient().CreateNetworkDrawable_48E970(int(id), rawCode&0x7fff, 0, 0)
	}
	if drawable == nil {
		return
	}
	if team := clientTeamByPacketID(data); team != nil {
		member := &drawable.TeamVal
		createTeamAt4191D0(team.IDVal, member, 0, uint32(rawCode), 0)
		colorServerRosterPlayer_4571A0(uint32(rawCode), uint32(team.IDVal))
	}
}

func clientTeamUpdatePacket(subtype byte, data []byte) {
	team := clientTeamByPacketID(data)
	if team == nil {
		return
	}
	switch subtype {
	case 4:
		var name [21]uint16
		for i := 0; i < len(name)-1; i++ {
			name[i] = binary.LittleEndian.Uint16(data[6+2*i : 8+2*i])
		}
		renameServerRosterTeam_418CD0(team, &name[0])
	case 5:
		ClearTeamPlayerMemberships_418D80(team)
	case 6:
		name := *(*[22]uint16)(unsafe.Pointer(team.NameUTF16()))
		GetServer().TeamRemove(team, false)
		removeServerRosterTeam_456EA0(&name[0])
	case 8:
		setTeamLessons(team, int32(binary.LittleEndian.Uint32(data[6:10])))
	}
}

func clientTeamPacket(data []byte) int {
	if len(data) < 2 || int(data[1]) >= len(clientTeamPacketSizes) {
		return -1
	}
	subtype := data[1]
	size := int(clientTeamPacketSizes[subtype])
	if size == 0 || len(data) < size {
		return -1
	}
	if subtype == 0 {
		size += 2 * int(data[15])
		if len(data) < size {
			return -1
		}
	}
	if !Nox_client_isConnected() {
		return size
	}
	switch subtype {
	case 0:
		clientTeamCreatePacket(data)
	case 1:
		clientTeamAddMemberPacket(data)
	case 2:
		code := binary.LittleEndian.Uint32(data[2:6])
		if member := teamObjectByNetCode418C80(code); member != nil {
			Nox_xxx_netChangeTeamMb_419570(member, code)
			colorServerRosterPlayer_4571A0(code, 0)
		}
	case 3:
		code := uint32(binary.LittleEndian.Uint16(data[6:8]))
		if member := teamObjectByNetCode418C80(code); member != nil {
			team := clientTeamByPacketID(data)
			if team != nil && changeTeamMembership_4196D0(member, team, code, 0) != 0 {
				colorServerRosterPlayer_4571A0(code, uint32(team.IDVal))
			}
		}
	case 4, 5, 6, 8:
		clientTeamUpdatePacket(subtype, data)
	case 7:
		GetServer().TeamsRemoveActive(false)
		resetServerRosterTeams_456FA0()
	case 9:
		GetServer().ResetTeamScores_417D00()
	case 12:
		code := binary.LittleEndian.Uint16(data[2:4])
		if player := lookupPlayerByNetCode417040(uint32(code)); player != nil {
			player.TeamHealthReportWord = player.TeamHealthReportWord&0xff00 | uint16(data[4])
		}
	}
	return size
}
