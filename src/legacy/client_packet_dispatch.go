package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

func Nox_xxx_netOnPacketRecvCli_48EA70_switch(a1 ntype.PlayerInd, a2 netmsg.Op, data []byte) int {
	if a2 == netmsg.MSG_INFORM {
		return clientInformPacket(data)
	}
	if size, handled := clientProgressPacket(a2, data); handled {
		return size
	}
	if size, handled := clientControlPacket(a1, a2, data); handled {
		return size
	}
	if size, handled := clientSettingsPacket(a2, data); handled {
		return size
	}
	switch a2 {
	case netmsg.MSG_GAUNTLET:
		return clientQuestPacket(data)
	case netmsg.MSG_TRADE:
		return clientTradePacket(data)
	case netmsg.MSG_TEAM_MSG:
		return clientTeamPacket(data)
	}
	if size := clientInventoryReportPacket(a2, data); size != 0 {
		return size
	}
	if size := clientScorePacket(a2, data); size != 0 {
		return size
	}
	if size := clientSessionPacket(a2, data); size != 0 {
		return size
	}
	switch a2 {
	case netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP, netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP,
		netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP, netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP,
		netmsg.MSG_REPORT_ARMOR_DEQUIP, netmsg.MSG_REPORT_WEAPON_DEQUIP:
		return clientLegacyEquipmentReport(a2, data)
	case netmsg.MSG_SIMPLE_OBJ, netmsg.MSG_COMPLEX_OBJ, netmsg.MSG_PLAYER_OBJ:
		return clientNativeObjectPacket(a1, a2, data)
	case netmsg.MSG_UPDATE_STREAM:
		// The full receiver owns update streams and their stream index.
		return 0
	default:
		if len(data) == 0 || data[0] != byte(a2) || DecodeNativeClientPacket == nil {
			return -1
		}
		return DecodeNativeClientPacket(a2, data)
	}
}
