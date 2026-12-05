package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

var clientControlPacketSizes = [256]uint8{
	netmsg.MSG_IMPORTANT_ACK:        5,
	netmsg.MSG_OUTGOING_CLIENT:      3,
	netmsg.MSG_KICK_NOTIFICATION:    1,
	netmsg.MSG_TIMEOUT_NOTIFICATION: 1,
	netmsg.MSG_CHAT_KILL:            3,
	netmsg.MSG_MESSAGES_KILL:        1,
	netmsg.MSG_TIMER_STATUS:         13,
	netmsg.MSG_REPORT_ALL_LATENCY:   5,
	netmsg.MSG_MUSIC_EVENT:          3,
	netmsg.MSG_MUSIC_PUSH_EVENT:     3,
	netmsg.MSG_MUSIC_POP_EVENT:      3,
}

func clientControlPacket(ind ntype.PlayerInd, op netmsg.Op, data []byte) (int, bool) {
	switch op {
	case netmsg.MSG_SEQ_IMPORTANT:
		return QueueClientSequencePacket_48D5A0(data, Nox_client_isConnected()), true
	case netmsg.MSG_VOTE:
		if len(data) >= 2 {
			switch data[1] {
			case 6:
				if len(data) >= 3 {
					setClientVoteOverlayMode(int32(data[2]))
					return 3, true
				}
			case 7:
				resetClientQuestVoteChoice_48D4A0()
				return 2, true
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
		wolDisconnectedNotice("Kicked", &legacyAddressableWords.wolKickedNoticePending_69B58C)
		return size, true
	case netmsg.MSG_TIMEOUT_NOTIFICATION:
		notifyWOLTimeout()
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
	case netmsg.MSG_IMPORTANT_ACK:
		acknowledgeImportantFrame(uint8(ind), binary.LittleEndian.Uint32(data[1:5]))
	case netmsg.MSG_CHAT_KILL:
		code := binary.LittleEndian.Uint16(data[1:3])
		if int16(code) == -8531 {
			ResetChatBubbles()
		} else {
			RemoveChatBubble(int(code))
		}
	case netmsg.MSG_MESSAGES_KILL:
		ResetCenterMessages_445450()
	case netmsg.MSG_TIMER_STATUS:
		frame := binary.LittleEndian.Uint32(data[9:13])
		if gameFrame()-frame >= 30 {
			Nox_xxx_netClientSend2_4E53C0(31, []byte{byte(netmsg.MSG_REQUEST_TIMER_STATUS)}, nil, 1)
		} else if binary.LittleEndian.Uint32(data[1:5]) != 0 {
			setMatchTimerStateNative_40A1F0(1)
			setMatchTimerRemainingMillisNative_40A310(int32(binary.LittleEndian.Uint32(data[5:9])))
		} else {
			setMatchTimerStateNative_40A1F0(0)
		}
	case netmsg.MSG_MUSIC_EVENT:
		QueueMusicTrack_43D9B0(uint32(data[1]), uint32(data[2]))
	case netmsg.MSG_MUSIC_PUSH_EVENT:
		pushScriptMusic_43DA80()
	case netmsg.MSG_MUSIC_POP_EVENT:
		restoreScriptMusic_43DAD0()
	}
	return size, true
}
