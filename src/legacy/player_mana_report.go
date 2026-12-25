package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

func NetReportTotalManaNative4D88C0(s *server.Server, recipient uint8, unit *server.Object) {
	netReportManaNative(s, int(recipient), unit, true)
}

func NetReportManaNative4D8930(s *server.Server, recipient uint8, unit *server.Object) int {
	result, _ := netReportManaNative(s, int(recipient), unit, false)
	return result
}

func netReportManaNative(s *server.Server, recipient int, unit *server.Object, includeMaximum bool) (int, bool) {
	if unit == nil || unit.ObjClass&object.ClassPlayer == 0 || unit.UpdateData == nil {
		return 0, false
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	if update.Player.PlayerClass() == 0 {
		return 0, false
	}
	var packet [7]byte
	length := 5
	packet[0] = byte(netmsg.MSG_REPORT_MANA)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(unit)))
	binary.LittleEndian.PutUint16(packet[3:], update.ManaCur)
	if includeMaximum {
		length = 7
		packet[0] = byte(netmsg.MSG_REPORT_TOTAL_MANA)
		binary.LittleEndian.PutUint16(packet[5:], update.ManaMax)
	}
	if s.ReplaceImportantPacket_4E5450 != nil {
		return s.ReplaceImportantPacket_4E5450(recipient, packet[:length], nil, 1), true
	}
	return int(replaceQueuedImportantPacket_4E5450(int32(recipient), packet[:length], nil, 1)), true
}
