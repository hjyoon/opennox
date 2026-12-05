package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	PlayerScoreReportSize             = 11   // GAME.EXE 004D8F0F.
	PlayerScoreReportNetCodeOffset    = 0x01 // 004D8F0A writes the low word of Object +0x24.
	PlayerScoreReportScoreOffset      = 0x03 // 004D8F1D writes Player +0x858.
	PlayerScoreReportDeathCountOffset = 0x07 // 004D8F37 writes Player +0x85C.

	TreasureReportSize          = 7    // GAME.EXE 004D8D07.
	TreasureReportNetCodeOffset = 0x01 // 004D8CF1 writes the encoded unit code.
	TreasureReportCountOffset   = 0x03 // 004D8D09 writes the low word of Player +0x868.
	TreasureReportGoalOffset    = 0x05 // 004D8D25 writes the low word of Player +0x86C.

	TeamScoreSetOperation   = 8    // GAME.EXE 004190CE and 0049327C.
	TeamScoreResetOperation = 9    // GAME.EXE 00417D39 and 004932B2.
	TeamScoreReportSize     = 10   // 004190C1.
	TeamScoreReportIDOffset = 0x02 // 004190D3 writes the zero-extended team ID.
	TeamScoreReportOffset   = 0x06 // 004190D7 writes Team +0x34.
)

// EncodePlayerScoreReport_4D8EF0 writes MSG_REPORT_LESSON at PE32 file offset 0xD8EF0.
func EncodePlayerScoreReport_4D8EF0(playerNetCode uint16, score int32, deathCount uint32) [PlayerScoreReportSize]byte {
	packet := [PlayerScoreReportSize]byte{byte(netmsg.MSG_REPORT_LESSON)}
	binary.LittleEndian.PutUint16(packet[PlayerScoreReportNetCodeOffset:], playerNetCode)
	binary.LittleEndian.PutUint32(packet[PlayerScoreReportScoreOffset:], uint32(score))
	binary.LittleEndian.PutUint32(packet[PlayerScoreReportDeathCountOffset:], deathCount)
	return packet
}

// EncodeTeamScoreReport_419090 writes MSG_TEAM_MSG with operation 8 at PE32 file offset 0x19090.
func EncodeTeamScoreReport_419090(teamID TeamID, score int32) [TeamScoreReportSize]byte {
	packet := [TeamScoreReportSize]byte{byte(netmsg.MSG_TEAM_MSG), TeamScoreSetOperation}
	binary.LittleEndian.PutUint32(packet[TeamScoreReportIDOffset:], uint32(teamID))
	binary.LittleEndian.PutUint32(packet[TeamScoreReportOffset:], uint32(score))
	return packet
}
