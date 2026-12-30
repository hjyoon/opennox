package legacy

import (
	"encoding/binary"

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
	teamRenameNameCodeUnits       = 20   // 004931E1 consumes the 40-byte name.
	teamHealthNetCodeOffset       = 0x02 // 004932D3
	teamHealthPercentOffset       = 0x04 // 004932E4
)

// Header and fixed packet sizes from the stream advances following 00492F4A.
// The descriptor has a variable UTF-16 name after its header.
var clientTeamMessageBaseSizes = [...]uint8{
	teamMessageDescribe:            teamDescriptorHeaderSize,
	teamMessageAddMember:           teamMemberPacketSize,
	teamMessageRemoveMember:        6,
	teamMessageMoveMember:          teamMemberPacketSize,
	teamMessageRename:              teamRenameNameOffset + 2*teamRenameNameCodeUnits,
	teamMessageClearMembers:        6,
	teamMessageRemoveTeam:          6,
	teamMessageRemoveAll:           2,
	server.TeamScoreSetOperation:   server.TeamScoreReportSize,
	server.TeamScoreResetOperation: 2,
	teamMessageMemberHealth:        5,
}

func lookupTeamInClientMessage(packet []byte) *server.Team {
	// The lookup at 00492FB3 and the update branches take the complete DWORD.
	teamID := binary.LittleEndian.Uint32(packet[teamMessageTeamIDOffset:])
	return GetServer().S().Teams.ByID_418AB0(teamID)
}

// GAME.EXE 00492F51 (PE32 file offset 0x92F51) receives a team descriptor.
func receiveTeamDescriptor_492F51(packet []byte) {
	var name [256]uint16
	nameCodeUnits := int(packet[teamDescriptorNameLengthOffset])
	for i := range nameCodeUnits {
		name[i] = binary.LittleEndian.Uint16(packet[teamDescriptorHeaderSize+2*i:])
	}
	colorIndex := server.TeamColor(packet[teamDescriptorColorOffset])
	if packet[teamDescriptorNameModeOffset] != 0 {
		title := teamMaterialTitleWide_418C20(uint32(colorIndex))
		formatWideStringArgs(name[:], title, nil, nil)
	}
	team := lookupTeamInClientMessage(packet)
	if team == nil {
		createID := server.TeamID(packet[teamMessageTeamIDOffset]) // 00492FC1 passes the low byte to team creation.
		team = GetServer().S().Teams.Create(createID)
		if team == nil {
			return
		}
	}
	team.SetNameUTF16(&name[0], 0)
	team.SetPrivateTeamID(binary.LittleEndian.Uint32(packet[teamDescriptorPrivateTeamIDOffset:]))
	applyTeamScore_419090(team, int32(binary.LittleEndian.Uint32(packet[teamDescriptorScoreOffset:])))
	team.ColorInd = colorIndex // 00493006 writes Team +0x38.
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
		requestRosterTeamJoin_419900(team, member, uint16(localNetCode))
	}
}

// GAME.EXE 00493080 (PE32 file offset 0x93080) receives a team member announcement.
func receiveTeamMemberAnnouncement_493080(packet []byte) {
	memberNetCode := binary.LittleEndian.Uint16(packet[teamMemberNetCodeOffset:])
	drawable := GetClient().Cli().Objs.ByNetCode(memberNetCode)
	if drawable == nil {
		objectTypeID := binary.LittleEndian.Uint16(packet[teamMemberTypeIDOffset:])
		drawable = GetClient().CreateNetworkDrawable_48E970(int(objectTypeID), memberNetCode&0x7fff, 0, 0)
	}
	if drawable == nil {
		return
	}
	if team := lookupTeamInClientMessage(packet); team != nil {
		member := &drawable.TeamVal
		createTeamAt4191D0(team.IDVal, member, 0, uint32(memberNetCode), 0)
		colorServerRosterPlayer_4571A0(uint32(memberNetCode), uint32(team.IDVal))
	}
}

func applyClientTeamUpdate(operation byte, packet []byte) {
	team := lookupTeamInClientMessage(packet)
	if team == nil {
		return
	}
	switch operation {
	case teamMessageRename:
		var name [teamRenameNameCodeUnits + 1]uint16
		for i := range teamRenameNameCodeUnits {
			name[i] = binary.LittleEndian.Uint16(packet[teamRenameNameOffset+2*i:])
		}
		renameServerRosterTeam_418CD0(team, &name[0])
	case teamMessageClearMembers:
		ClearTeamPlayerMemberships_418D80(team)
	case teamMessageRemoveTeam:
		name := team.NameCodeUnits() // The name is copied before removal at 00493237.
		GetServer().TeamRemove(team, false)
		removeServerRosterTeam_456EA0(&name[0])
	case server.TeamScoreSetOperation:
		score := int32(binary.LittleEndian.Uint32(packet[server.TeamScoreReportOffset:])) // GAME.EXE 0049329D.
		applyTeamScore_419090(team, score)
	}
}

// GAME.EXE 00492F3C (PE32 file offset 0x92F3C) dispatches MSG_TEAM_MSG by operation.
func receiveTeamMessage_492F3C(packet []byte) int {
	if len(packet) <= teamMessageOperationOffset {
		return -1
	}
	operation := packet[teamMessageOperationOffset]
	if int(operation) >= len(clientTeamMessageBaseSizes) {
		return -1
	}
	packetSize := int(clientTeamMessageBaseSizes[operation])
	if packetSize == 0 || len(packet) < packetSize {
		return -1
	}
	if operation == teamMessageDescribe {
		packetSize += 2 * int(packet[teamDescriptorNameLengthOffset])
		if len(packet) < packetSize {
			return -1
		}
	}
	if !Nox_client_isConnected() {
		return packetSize
	}
	switch operation {
	case teamMessageDescribe:
		receiveTeamDescriptor_492F51(packet)
	case teamMessageAddMember:
		receiveTeamMemberAnnouncement_493080(packet)
	case teamMessageRemoveMember:
		memberNetCode := binary.LittleEndian.Uint32(packet[teamRemoveMemberNetCodeOffset:])
		if member := teamObjectByNetCode418C80(memberNetCode); member != nil {
			RemoveObjectTeamMembership_419570(member, memberNetCode)
			colorServerRosterPlayer_4571A0(memberNetCode, 0)
		}
	case teamMessageMoveMember:
		memberNetCode := uint32(binary.LittleEndian.Uint16(packet[teamMemberNetCodeOffset:]))
		if member := teamObjectByNetCode418C80(memberNetCode); member != nil {
			team := lookupTeamInClientMessage(packet)
			if team != nil && changeTeamMembership_4196D0(member, team, memberNetCode, 0) != 0 {
				colorServerRosterPlayer_4571A0(memberNetCode, uint32(team.IDVal))
			}
		}
	case teamMessageRename, teamMessageClearMembers, teamMessageRemoveTeam, server.TeamScoreSetOperation:
		applyClientTeamUpdate(operation, packet)
	case teamMessageRemoveAll:
		GetServer().TeamsRemoveActive(false)
		resetServerRosterTeams_456FA0()
	case server.TeamScoreResetOperation:
		GetServer().ResetTeamScores_417D00()
	case teamMessageMemberHealth:
		memberNetCode := binary.LittleEndian.Uint16(packet[teamHealthNetCodeOffset:])
		if player := lookupPlayerByNetCode417040(uint32(memberNetCode)); player != nil {
			healthPercent := uint16(packet[teamHealthPercentOffset])
			player.TeamHealthReportWord = player.TeamHealthReportWord&0xff00 | healthPercent
		}
	}
	return packetSize
}
