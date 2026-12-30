package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 0048F23C requests a new report when this unsigned frame age is reached.
const matchTimerStatusRefreshAgeFrames_48F23C = 30

var clientControlPacketSizes = [256]uint8{
	netmsg.MSG_OUTGOING_CLIENT:      3,
	netmsg.MSG_KICK_NOTIFICATION:    1,
	netmsg.MSG_TIMEOUT_NOTIFICATION: 1,
	netmsg.MSG_CHAT_KILL:            3,
	netmsg.MSG_MESSAGES_KILL:        1,
	netmsg.MSG_REPORT_ALL_LATENCY:   5,
	netmsg.MSG_MUSIC_EVENT:          3,
	netmsg.MSG_MUSIC_PUSH_EVENT:     3,
	netmsg.MSG_MUSIC_POP_EVENT:      3,
}

func clientControlPacket(ind ntype.PlayerInd, op netmsg.Op, data []byte) (int, bool) {
	switch op {
	case netmsg.MSG_IMPORTANT_ACK:
		return importantQueue.ReceiveClientAcknowledgment_48EA70(ind, data, Nox_client_isConnected), true
	case netmsg.MSG_SEQ_IMPORTANT:
		return QueueClientSequencePacket_48D5A0(data, Nox_client_isConnected()), true
	case netmsg.MSG_TIMER_STATUS:
		return importantQueue.ReceiveMatchTimerStatus_48F229(data, Nox_client_isConnected), true
	case netmsg.MSG_VOTE:
		// GAME.EXE 00494268 (PE32 file offset 0x94268) dispatches vote reports.
		if len(data) >= server.NetworkVoteControlPacketSize51BAD0 {
			switch data[1] {
			case server.VotePacketSetIndicator:
				if len(data) >= server.VoteIndicatorPacketSize507190 {
					applyVoteIndicatorMode_48D4B0(int32(data[2]))
					return server.VoteIndicatorPacketSize507190, true
				}
			case server.VotePacketClearQuestReset:
				resetClientQuestVoteChoice_48D4A0()
				return server.NetworkVoteControlPacketSize51BAD0, true
			}
		}
		return -1, true
	}
	size := int(clientControlPacketSizes[op])
	if size == 0 {
		return 0, false
	}
	if len(data) < size {
		return -1, true
	}
	switch op {
	case netmsg.MSG_OUTGOING_CLIENT:
		return size, true
	case netmsg.MSG_KICK_NOTIFICATION:
		notifyWOLKick_43B6E0()
		return size, true
	case netmsg.MSG_TIMEOUT_NOTIFICATION:
		notifyWOLTimeout_43B750()
		return size, true
	case netmsg.MSG_REPORT_ALL_LATENCY:
		if player := lookupPlayerByNetCode417040(uint32(binary.LittleEndian.Uint16(data[1:3]))); player != nil {
			player.SetClientLatency(binary.LittleEndian.Uint16(data[3:5]))
		}
		return size, true
	}
	if !Nox_client_isConnected() {
		return size, true
	}
	switch op {
	case netmsg.MSG_CHAT_KILL:
		code := binary.LittleEndian.Uint16(data[1:3])
		if int16(code) == -8531 {
			ResetChatBubbles_48E940()
		} else {
			RemoveChatBubble_48E8E0(int(code))
		}
	case netmsg.MSG_MESSAGES_KILL:
		ResetCenterMessages_445450()
	case netmsg.MSG_MUSIC_EVENT:
		QueueMusicTrack_43D9B0(uint32(data[1]), uint32(data[2]))
	case netmsg.MSG_MUSIC_PUSH_EVENT:
		pushScriptMusic_43DA80()
	case netmsg.MSG_MUSIC_POP_EVENT:
		restoreScriptMusic_43DAD0()
	}
	return size, true
}

func (q *ImportantPacketQueue) ReceiveClientAcknowledgment_48EA70(ind ntype.PlayerInd, data []byte, connected func() bool) int {
	const size = 5
	if len(data) < size {
		return -1
	}
	if connected() {
		q.AcknowledgeFrame_4E55A0(ind, binary.LittleEndian.Uint32(data[1:size]))
	}
	return size
}

// ReceiveMatchTimerStatus_48F229 applies a connected client's timer report.
// GAME.EXE PE32 file offset 0x8F229.
func (q *ImportantPacketQueue) ReceiveMatchTimerStatus_48F229(packet []byte, connected func() bool) int {
	const size = server.MatchTimerStatusPacketSize
	if len(packet) < size {
		return -1
	}
	if !connected() {
		return size
	}
	serverFrame := binary.LittleEndian.Uint32(packet[server.MatchTimerStatusServerFrameOffset:])
	if q.frame()-serverFrame >= matchTimerStatusRefreshAgeFrames_48F23C {
		request := [...]byte{byte(netmsg.MSG_REQUEST_TIMER_STATUS)}
		q.QueueClientPacket_4E53C0(server.HostPlayerIndex, request[:], nil, 1)
		return size
	}
	world := q.world
	active := world == nil
	if active {
		world = activeGameSettingsWorld()
	}
	if binary.LittleEndian.Uint32(packet[server.MatchTimerStatusEnabledOffset:]) != 0 {
		setMatchTimerEnabledInWorld_40A1F0(world, active, 1)
		remainingMillis := int32(binary.LittleEndian.Uint32(packet[server.MatchTimerStatusRemainingMillisOffset:]))
		setMatchTimerDeadlineFromRemainingMillisInWorld_40A310(world, remainingMillis)
	} else {
		setMatchTimerEnabledInWorld_40A1F0(world, active, 0)
	}
	return size
}
