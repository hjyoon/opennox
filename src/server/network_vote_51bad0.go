package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	NetworkVoteControlPacketSize51BAD0 = 2
	NetworkVoteNamedPacketSize51BAD0   = 52
	VoteIndicatorPacketSize507190      = 3
)

// Vote record kinds stored at PE32 +0x00 by GAME.EXE 00506A60.
const (
	VoteTypeArenaKick         = 0
	VoteTypeArenaKickOverride = 1 // The named commands at 0051CB18 and 0051CB71 force the arena kind.
	VoteTypeQuestReset        = 2
	VoteTypeQuestKick         = 3
)

// MSG_VOTE commands are read at GAME.EXE 0051CAC2 and 0049426A.
const (
	VotePacketSubmitKick         = 0 // Uses the current game mode.
	VotePacketSubmitArenaKick    = 1
	VotePacketWithdrawKick       = 2 // Uses the current game mode.
	VotePacketWithdrawArenaKick  = 3
	VotePacketSubmitQuestReset   = 4
	VotePacketWithdrawQuestReset = 5
	VotePacketSetIndicator       = 6
	VotePacketClearQuestReset    = 7
)

const (
	VoteIndicatorHidden = 0
	VoteIndicatorShown  = 1 // 0048D4B4 compares the report value with exactly one.
)

// DecodeVotePacket51BAD0 decodes the command at GAME.EXE 0051CAC0 (PE32 file
// offset 0x11CAC0). The returned target name includes a spare terminator.
func DecodeVotePacket51BAD0(data []byte, questMode bool) (voteType int, withdraw bool, targetName []uint16, size int) {
	if len(data) < NetworkVoteControlPacketSize51BAD0 {
		return 0, false, nil, 0
	}
	command := data[1]
	switch command {
	case VotePacketSubmitKick, VotePacketSubmitArenaKick, VotePacketWithdrawKick, VotePacketWithdrawArenaKick:
		if len(data) < NetworkVoteNamedPacketSize51BAD0 {
			return 0, false, nil, 0
		}
		const targetNameUnits = (NetworkVoteNamedPacketSize51BAD0 - NetworkVoteControlPacketSize51BAD0) / 2
		targetName = make([]uint16, targetNameUnits+1)
		for i := range targetNameUnits {
			nameOffset := NetworkVoteControlPacketSize51BAD0 + 2*i
			targetName[i] = binary.LittleEndian.Uint16(data[nameOffset : nameOffset+2])
		}
		voteType = VoteTypeArenaKick
		if command == VotePacketSubmitArenaKick || command == VotePacketWithdrawArenaKick {
			voteType = VoteTypeArenaKickOverride
		} else if questMode {
			voteType = VoteTypeQuestKick
		}
		withdraw = command == VotePacketWithdrawKick || command == VotePacketWithdrawArenaKick
		return voteType, withdraw, targetName, NetworkVoteNamedPacketSize51BAD0
	case VotePacketSubmitQuestReset, VotePacketWithdrawQuestReset:
		return VoteTypeQuestReset, command == VotePacketWithdrawQuestReset, nil, NetworkVoteControlPacketSize51BAD0
	default:
		return 0, false, nil, 0
	}
}

// EncodeVoteIndicatorPacket_507190 builds the three bytes sent by GAME.EXE
// 00507190 (PE32 file offset 0x107190).
func EncodeVoteIndicatorPacket_507190(visibility byte) [VoteIndicatorPacketSize507190]byte {
	return [VoteIndicatorPacketSize507190]byte{byte(netmsg.MSG_VOTE), VotePacketSetIndicator, visibility}
}
