package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	teamMessageOperationOffset = 0x01
	teamMessageTeamIDOffset    = 0x02
	teamMessageDescribe        = 0 // GAME.EXE 004197F3.
	teamMessageAddMember       = 1 // GAME.EXE 004198C8.

	teamDescriptorPrivateTeamIDOffset = 0x06 // 004197D8 serializes Team +0x3C.
	teamDescriptorScoreOffset         = 0x0A // 004197F8 serializes Team +0x34.
	teamDescriptorJoinFlagsOffset     = 0x0E // 00419815 enables auto-join in CoopTeam.
	teamDescriptorNameLengthOffset    = 0x0F // 00419823 stores the UTF-16 code-unit count.
	teamDescriptorColorOffset         = 0x10 // 00419801 sends Team +0x38.
	teamDescriptorNameModeOffset      = 0x11 // 00419805 sends the low byte of Team +0x44.
	teamDescriptorHeaderSize          = 0x12 // 00419868 starts the UTF-16 name.
	teamDescriptorAutoJoinFlag        = 1    // 00493014 tests this bit on receipt.

	teamMemberNetCodeOffset = 0x06 // 004198CD writes the low word of the object net code.
	teamMemberTypeIDOffset  = 0x08 // 004198EA writes Object +0x04.
	teamMemberPacketSize    = 0x0A // 004198E6 sends ten bytes.
)

func teamDescriptorHeader(team *server.Team, coopTeam func() bool) (header [teamDescriptorHeaderSize]byte, size int) {
	// GAME.EXE 004197D0 reads the team fields before checking the mode and scanning the name.
	binary.LittleEndian.PutUint32(header[teamDescriptorPrivateTeamIDOffset:], uint32(team.PrivateTeamID()))
	binary.LittleEndian.PutUint32(header[teamMessageTeamIDOffset:], uint32(team.ID()))
	header[0] = byte(netmsg.MSG_TEAM_MSG)
	header[teamMessageOperationOffset] = teamMessageDescribe
	binary.LittleEndian.PutUint32(header[teamDescriptorScoreOffset:], uint32(team.Score))
	header[teamDescriptorColorOffset] = byte(team.ColorInd)
	header[teamDescriptorNameModeOffset] = byte(team.NameMode())
	if coopTeam() {
		header[teamDescriptorJoinFlagsOffset] = teamDescriptorAutoJoinFlag
	}
	name := team.NameCodeUnits()
	header[teamDescriptorNameLengthOffset] = byte(alloc.StrLenS(name[:]))
	return header, len(header) + 2*int(header[teamDescriptorNameLengthOffset])
}

func writeTeamDescriptor(packet []byte, header [teamDescriptorHeaderSize]byte, team *server.Team) {
	copy(packet, header[:])
	name := team.NameCodeUnits()
	nameField := packet[len(header):]
	for i := range len(nameField) / 2 {
		binary.LittleEndian.PutUint16(nameField[2*i:], name[i])
	}
}

// GAME.EXE 004197C0 (PE32 file offset 0x197C0) sends one team description to a recipient.
func sendTeamDescriptor_4197C0(team *server.Team, recipient int32) {
	importantQueue.sendTeamDescriptor_4197C0(team, recipient)
}

func (q *ImportantPacketQueue) sendTeamDescriptor_4197C0(team *server.Team, recipient int32) {
	if team == nil {
		return
	}
	header, size := teamDescriptorHeader(team, func() bool {
		return GameFlagsInWorld_40A5B0(q.world).Has(noxflags.GameModeCoopTeam)
	})
	var storage [teamDescriptorHeaderSize + 2*255]byte
	packet := storage[:size]
	writeTeamDescriptor(packet, header, team)
	q.enqueueImportantPacket_4E5030(recipient, packet, nil, 1, server.ImportantPacketSequenced)
}

// GAME.EXE 004198A0 (PE32 file offset 0x198A0) packs one team membership announcement.
func encodeTeamMemberAnnouncement_4198A0(teamID server.TeamID, objectNetCode, objectTypeID uint16) [teamMemberPacketSize]byte {
	packet := [teamMemberPacketSize]byte{byte(netmsg.MSG_TEAM_MSG), teamMessageAddMember}
	binary.LittleEndian.PutUint32(packet[teamMessageTeamIDOffset:], uint32(teamID))
	binary.LittleEndian.PutUint16(packet[teamMemberNetCodeOffset:], objectNetCode)
	binary.LittleEndian.PutUint16(packet[teamMemberTypeIDOffset:], objectTypeID)
	return packet
}
