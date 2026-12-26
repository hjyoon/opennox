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

func reportCreatureStatus(world *server.Server, op netmsg.Op, recipient int, unit *server.Object, send func(int, []byte) int) int {
	packet := server.ObjectTypePacket(op, unit)
	if op == netmsg.MSG_REPORT_ACQUIRE_CREATURE && GameFlagsInWorld_40A5B0(world).Has(noxflags.GameMapIOInProgress) {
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
	ReportAcquiredCreatureInWorld_4D91A0(GetServer().S(), recipient, unit)
}

// ReportAcquiredCreatureInWorld_4D91A0 marks the creature type during the sending world's map I/O.
func ReportAcquiredCreatureInWorld_4D91A0(world *server.Server, recipient int, unit *server.Object) int {
	return reportCreatureStatus(world, netmsg.MSG_REPORT_ACQUIRE_CREATURE, int(int32(recipient)), unit, reportCreaturePacketSender(world))
}
