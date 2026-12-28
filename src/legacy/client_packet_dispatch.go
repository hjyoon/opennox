package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

func Nox_xxx_netOnPacketRecvCli_48EA70_switch(playerIndex ntype.PlayerInd, op netmsg.Op, data []byte) int {
	if op == netmsg.MSG_INFORM {
		return receiveClientInform_4C9BF0(data)
	}
	if size, handled := clientProgressPacket(op, data); handled {
		return size
	}
	if size, handled := clientControlPacket(playerIndex, op, data); handled {
		return size
	}
	if size, handled := dispatchClientSettingsPacket(op, data); handled {
		return size
	}
	switch op {
	case netmsg.MSG_GAUNTLET:
		return clientQuestPacket(data)
	case netmsg.MSG_TRADE:
		return receiveClientTradePacket_4937C5(data)
	case netmsg.MSG_TEAM_MSG:
		return receiveTeamMessage_492F3C(data)
	}
	if size := clientInventoryReportPacket(op, data); size != 0 {
		return size
	}
	if size := receiveClientScoreOrWinnerPacket(op, data); size != 0 {
		return size
	}
	if size := clientSessionPacket(op, data); size != 0 {
		return size
	}
	switch op {
	case netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP, netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP,
		netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP, netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP,
		netmsg.MSG_REPORT_ARMOR_DEQUIP, netmsg.MSG_REPORT_WEAPON_DEQUIP:
		return clientLegacyEquipmentReport(op, data)
	case netmsg.MSG_SIMPLE_OBJ, netmsg.MSG_COMPLEX_OBJ, netmsg.MSG_PLAYER_OBJ:
		return clientNativeObjectPacket(playerIndex, op, data)
	case netmsg.MSG_UPDATE_STREAM:
		// The full receiver owns update streams and their stream index.
		return 0
	default:
		if len(data) == 0 || data[0] != byte(op) || DecodeNativeClientPacket == nil {
			return -1
		}
		return DecodeNativeClientPacket(op, data)
	}
}
