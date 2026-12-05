package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func reportCreatureTotalHealth(recipient int, unit *server.Object, send func(int, []byte) int) int {
	packet, ok := server.CreatureTotalHealthPacket(unit)
	if !ok {
		return 0
	}
	return send(recipient, packet[:])
}

func reportCreatureStatus(op netmsg.Op, recipient int, unit *server.Object, send func(int, []byte) int) int {
	packet := server.ObjectTypePacket(op, unit)
	if op == netmsg.MSG_REPORT_ACQUIRE_CREATURE && noxflags.HasGame(noxflags.GameMapIOInProgress) {
		packet[4] |= 0x80
	}
	send(recipient, packet[:])
	return reportCreatureTotalHealth(recipient, unit, send)
}

func creatureUnmonitorPacket(unit *server.Object) [3]byte {
	code := uint16(server.ObjectNetCode(unit))
	return [3]byte{byte(netmsg.MSG_REPORT_UNMONITOR_CREATURE), byte(code), byte(code >> 8)}
}

func reportCreaturePacketSender(s *server.Server) func(int, []byte) int {
	return func(recipient int, packet []byte) int {
		return s.QueueSequencedImportantPacket_4E5390(recipient, packet, nil, 1)
	}
}

func Nox_xxx_netReportAcquireCreature_4D91A0(recipient int, unit *server.Object) {
	reportCreatureStatus(netmsg.MSG_REPORT_ACQUIRE_CREATURE, int(int32(recipient)), unit, reportCreaturePacketSender(GetServer().S()))
}
