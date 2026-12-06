package legacy

import (
	"encoding/binary"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00492F4A jumps to these handlers through the table at 00494690.
const (
	teamMessageRemoveMember = 2  // 0049311E
	teamMessageMoveMember   = 3  // 00493157
	teamMessageRename       = 4  // 004931BB
	teamMessageClearMembers = 5  // 004931E9
	teamMessageRemoveTeam   = 6  // 00493213
	teamMessageRemoveAll    = 7  // 0049325C
	teamMessageMemberHealth = 12 // 004932C8

	teamRemoveMemberNetCodeOffset = 0x02 // 00493127
	teamRenameNameOffset          = 0x06 // 004931D4
	teamHealthNetCodeOffset       = 0x02 // 004932D3
	teamHealthPercentOffset       = 0x04 // 004932E4
)

var clientTeamMessageSizes = [...]uint8{
	teamMessageDescribe:            teamDescriptorHeaderSize,
	teamMessageAddMember:           teamMemberPacketSize,
	teamMessageRemoveMember:        6,
	teamMessageMoveMember:          10,
	teamMessageRename:              46,
	teamMessageClearMembers:        6,
	teamMessageRemoveTeam:          6,
	teamMessageRemoveAll:           2,
	server.TeamScoreSetOperation:   server.TeamScoreReportSize,
	server.TeamScoreResetOperation: 2,
	teamMessageMemberHealth:        5,
}

func clientTeamByPacketID(packet []byte) *server.Team {
	return GetServer().S().Teams.ByID(server.TeamID(binary.LittleEndian.Uint32(packet[teamMessageTeamIDOffset:])))
}

// GAME.EXE 00492F51 (PE32 file offset 0x92F51) receives a team descriptor.
func receiveTeamDescriptor_492F51(packet []byte) {
	var name [256]uint16
	nameCodeUnits := int(packet[teamDescriptorNameLengthOffset])
	for i := range nameCodeUnits {
		name[i] = binary.LittleEndian.Uint16(packet[teamDescriptorHeaderSize+2*i:])
	}
	colorIndex := packet[teamDescriptorColorOffset]
	if packet[teamDescriptorNameModeOffset] != 0 {
		title := teamMaterialTitleWide_418C20(uint32(colorIndex))
		formatWideStringArgs(name[:], title, nil, nil)
	}
	team := clientTeamByPacketID(packet)
	if team == nil {
		team = GetServer().S().Teams.Create(server.TeamID(packet[teamMessageTeamIDOffset]))
		if team == nil {
			return
		}
	}
	team.SetNameUTF16(&name[0], 0)
	team.SetPrivateTeamID(binary.LittleEndian.Uint32(packet[teamDescriptorPrivateTeamIDOffset:]))
	applyTeamScore_419090(team, int32(binary.LittleEndian.Uint32(packet[teamDescriptorScoreOffset:])))
	team.SetDefaultIndex(colorIndex)
	addServerRosterTeam_457230(&name[0])
	if packet[teamDescriptorJoinFlagsOffset]&teamDescriptorAutoJoinFlag == 0 {
		return
	}
	localNetCode := uint32(ClientPlayerNetCode())
	member := teamObjectByNetCode418C80(localNetCode)
	if member == nil {
		return
	}
	if noxflags.HasGame(noxflags.GameHost) {
		createTeamAt4191D0(team.IDVal, member, 1, localNetCode, 1)
	} else {
		requestRosterTeamChange(team, member, uint16(localNetCode), 10)
	}
}

// GAME.EXE 00493080 (PE32 file offset 0x93080) receives a team member announcement.
func receiveTeamMemberAnnouncement_493080(packet []byte) {
	wireNetCode := binary.LittleEndian.Uint16(packet[teamMemberNetCodeOffset:])
	drawable := GetClient().Cli().Objs.ByNetCode(wireNetCode)
	if drawable == nil {
		objectTypeID := binary.LittleEndian.Uint16(packet[teamMemberTypeIDOffset:])
		drawable = GetClient().CreateNetworkDrawable_48E970(int(objectTypeID), wireNetCode&0x7fff, 0, 0)
	}
	if drawable == nil {
		return
	}
	if team := clientTeamByPacketID(packet); team != nil {
		member := &drawable.TeamVal
		createTeamAt4191D0(team.IDVal, member, 0, uint32(wireNetCode), 0)
		colorServerRosterPlayer_4571A0(uint32(wireNetCode), uint32(team.IDVal))
	}
}

func clientTeamUpdatePacket(operation byte, data []byte) {
	team := clientTeamByPacketID(data)
	if team == nil {
		return
	}
	switch operation {
	case teamMessageRename:
		var name [21]uint16
		for i := 0; i < len(name)-1; i++ {
			name[i] = binary.LittleEndian.Uint16(data[teamRenameNameOffset+2*i:])
		}
		renameServerRosterTeam_418CD0(team, &name[0])
	case teamMessageClearMembers:
		ClearTeamPlayerMemberships_418D80(team)
	case teamMessageRemoveTeam:
		name := *(*[22]uint16)(unsafe.Pointer(team.NameUTF16()))
		GetServer().TeamRemove(team, false)
		removeServerRosterTeam_456EA0(&name[0])
	case server.TeamScoreSetOperation:
		score := int32(binary.LittleEndian.Uint32(data[server.TeamScoreReportOffset:])) // GAME.EXE 0049329D.
		applyTeamScore_419090(team, score)
	}
}

// GAME.EXE 00492F3C (PE32 file offset 0x92F3C) dispatches MSG_TEAM_MSG by operation.
func receiveTeamMessage_492F3C(data []byte) int {
	if len(data) <= teamMessageOperationOffset || int(data[teamMessageOperationOffset]) >= len(clientTeamMessageSizes) {
		return -1
	}
	operation := data[teamMessageOperationOffset]
	size := int(clientTeamMessageSizes[operation])
	if size == 0 || len(data) < size {
		return -1
	}
	if operation == teamMessageDescribe {
		size += 2 * int(data[teamDescriptorNameLengthOffset])
		if len(data) < size {
			return -1
		}
	}
	if !Nox_client_isConnected() {
		return size
	}
	switch operation {
	case teamMessageDescribe:
		receiveTeamDescriptor_492F51(data)
	case teamMessageAddMember:
		receiveTeamMemberAnnouncement_493080(data)
	case teamMessageRemoveMember:
		memberNetCode := binary.LittleEndian.Uint32(data[teamRemoveMemberNetCodeOffset:])
		if member := teamObjectByNetCode418C80(memberNetCode); member != nil {
			Nox_xxx_netChangeTeamMb_419570(member, memberNetCode)
			colorServerRosterPlayer_4571A0(memberNetCode, 0)
		}
	case teamMessageMoveMember:
		memberNetCode := uint32(binary.LittleEndian.Uint16(data[teamMemberNetCodeOffset:]))
		if member := teamObjectByNetCode418C80(memberNetCode); member != nil {
			team := clientTeamByPacketID(data)
			if team != nil && changeTeamMembership_4196D0(member, team, memberNetCode, 0) != 0 {
				colorServerRosterPlayer_4571A0(memberNetCode, uint32(team.IDVal))
			}
		}
	case teamMessageRename, teamMessageClearMembers, teamMessageRemoveTeam, server.TeamScoreSetOperation:
		clientTeamUpdatePacket(operation, data)
	case teamMessageRemoveAll:
		GetServer().TeamsRemoveActive(false)
		resetServerRosterTeams_456FA0()
	case server.TeamScoreResetOperation:
		GetServer().ResetTeamScores_417D00()
	case teamMessageMemberHealth:
		memberNetCode := binary.LittleEndian.Uint16(data[teamHealthNetCodeOffset:])
		if player := lookupPlayerByNetCode417040(uint32(memberNetCode)); player != nil {
			player.TeamHealthReportWord = player.TeamHealthReportWord&0xff00 | uint16(data[teamHealthPercentOffset])
		}
	}
	return size
}
