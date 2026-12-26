package server

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
)

// GAME.EXE 00455D80 and 00456140 use these state bytes to select the HUD display.
const (
	TeamFlagAtHome  = 0
	TeamFlagCarried = 1
	TeamFlagDropped = 2

	GameBallAtHome        = 0
	GameBallAway          = 1
	GameBallCarriedByRed  = 2
	GameBallCarriedByBlue = 4
)

// GameBallStatusRecord is the PE32 record at 0075318C returned by GAME.EXE 004E8310.
type GameBallStatusRecord struct {
	State          uint8  // PE32 +0x00. Written at 004E829F.
	Reserved       uint8  // PE32 +0x01. Padding before the net code.
	CarrierNetCode uint16 // PE32 +0x02. Written at 004E82A4.
}

// TeamFlagStatusRecord is an entry in the PE32 table at 00753190 returned by GAME.EXE 004E8320.
type TeamFlagStatusRecord struct {
	TeamID            uint8  // PE32 +0x00. Written at 004E82E1.
	FlagMaterialIndex uint8  // PE32 +0x01. Written at 004E82E7 from the material index resolved at 004ECBD0.
	State             uint8  // PE32 +0x02. Written at 004E82EE.
	Reserved          uint8  // PE32 +0x03. Padding before the net code.
	CarrierNetCode    uint16 // PE32 +0x04. Written at 004E82F9.
}

// GameBallStatusRecord_4E8310 returns the ball carried state for this world.
func (s *Server) GameBallStatusRecord_4E8310() *GameBallStatusRecord {
	return &s.gameBallStatus_75318C
}

// TeamFlagStatusRecord_4E8320 selects the status record by the full byte team ID.
func (s *Server) TeamFlagStatusRecord_4E8320(teamID uint8) *TeamFlagStatusRecord {
	return &s.teamFlagStatus_753190[teamID]
}

const (
	GameBallStatusRecordSizePE32 = 4
	TeamFlagStatusRecordSizePE32 = 6 // 004E832C selects the record at 6 * team ID.
)

var (
	_ = [1]struct{}{}[GameBallStatusRecordSizePE32-unsafe.Sizeof(GameBallStatusRecord{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(GameBallStatusRecord{}.State)]
	_ = [1]struct{}{}[1-unsafe.Offsetof(GameBallStatusRecord{}.Reserved)]
	_ = [1]struct{}{}[2-unsafe.Offsetof(GameBallStatusRecord{}.CarrierNetCode)]

	_ = [1]struct{}{}[TeamFlagStatusRecordSizePE32-unsafe.Sizeof(TeamFlagStatusRecord{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(TeamFlagStatusRecord{}.TeamID)]
	_ = [1]struct{}{}[1-unsafe.Offsetof(TeamFlagStatusRecord{}.FlagMaterialIndex)]
	_ = [1]struct{}{}[2-unsafe.Offsetof(TeamFlagStatusRecord{}.State)]
	_ = [1]struct{}{}[3-unsafe.Offsetof(TeamFlagStatusRecord{}.Reserved)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(TeamFlagStatusRecord{}.CarrierNetCode)]
)

const (
	TeamFlagStatusPacketStateOffset         = 0x01 // GAME.EXE 004D95AF.
	TeamFlagStatusPacketTeamIDOffset        = 0x02 // GAME.EXE 004D95C3.
	TeamFlagStatusPacketMaterialIndexOffset = 0x03 // GAME.EXE 004D95B5.
	TeamFlagStatusPacketCarrierOffset       = 0x04 // GAME.EXE 004D95D5.
	TeamFlagStatusPacketSize                = 6    // GAME.EXE 004D95CC.

	GameBallStatusPacketStateOffset   = 0x01 // GAME.EXE 004D95FC.
	GameBallStatusPacketCarrierOffset = 0x02 // GAME.EXE 004D9613.
	GameBallStatusPacketSize          = 4    // GAME.EXE 004D960A.
)

// EncodeTeamFlagStatusPacket_4D95A0 packs the CTF status message at PE32 file offset 0xD95A0.
func EncodeTeamFlagStatusPacket_4D95A0(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) [TeamFlagStatusPacketSize]byte {
	packet := [TeamFlagStatusPacketSize]byte{byte(netmsg.MSG_REPORT_FLAG_STATUS)}
	packet[TeamFlagStatusPacketStateOffset] = flagState
	packet[TeamFlagStatusPacketTeamIDOffset] = teamID
	packet[TeamFlagStatusPacketMaterialIndexOffset] = flagMaterialIndex
	binary.LittleEndian.PutUint16(packet[TeamFlagStatusPacketCarrierOffset:], carrierNetCode)
	return packet
}

// EncodeGameBallStatusPacket_4D95F0 packs the FlagBall status message at PE32 file offset 0xD95F0.
func EncodeGameBallStatusPacket_4D95F0(ballState uint8, carrierNetCode uint16) [GameBallStatusPacketSize]byte {
	packet := [GameBallStatusPacketSize]byte{byte(netmsg.MSG_REPORT_BALL_STATUS)}
	packet[GameBallStatusPacketStateOffset] = ballState
	binary.LittleEndian.PutUint16(packet[GameBallStatusPacketCarrierOffset:], carrierNetCode)
	return packet
}
