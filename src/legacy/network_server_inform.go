package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004DA180 (PE32 file offset 0xDA180) broadcasts a legacy inform
// payload. The single-value branch reads a 32-bit value from the caller. The
// two-value and death branches write the header into the caller's packet.
func broadcastInformPayload_4DA180(subtype int32, payload *byte) int32 {
	var storage [server.InformSingleValueSize]byte
	var packet []byte
	switch subtype {
	case server.InformPlayerTimeout, server.InformFlagRetrieved, server.InformFlagRespawned,
		server.InformPlayerExited, server.InformPlayerExitedWarp, server.InformQuestStage:
		packet = storage[:]
		copy(packet[server.InformFirstValueOffset:], unsafe.Slice(payload, server.InformSingleValueSize-server.InformFirstValueOffset))
	case server.InformFlagCaptured, server.InformFlagPickedUp, server.InformFlagDropped,
		server.InformFlagBallGoal, server.InformCrownPickedUp, server.InformCrownDropped:
		packet = unsafe.Slice(payload, server.InformTwoValueSize)
	case server.InformPlayerDeath:
		packet = unsafe.Slice(payload, server.InformDeathSize)
	default:
		return subtype
	}
	packet[0], packet[server.InformSubtypeOffset] = byte(netmsg.MSG_INFORM), byte(subtype)
	GetServer().S().BroadcastInformPacket_4DA180(packet)
	return 0
}

func BroadcastInformPayload_4DA180(subtype int, payload unsafe.Pointer) {
	broadcastInformPayload_4DA180(int32(subtype), (*byte)(payload))
}

func broadcastInformToActivePlayers(s *server.Server, packet []byte) {
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		if player.PlayerUnit != nil {
			s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet)
		}
	}
}

func broadcastInformSingleValue_4DA180(s *server.Server, subtype uint32, value uint32) {
	packet := server.EncodeInformSingleValue(uint8(subtype), value)
	broadcastInformToActivePlayers(s, packet[:])
}

func broadcastInformTwoValues_4DA180(s *server.Server, subtype uint32, firstValue, secondValue uint32) {
	packet := server.EncodeInformTwoValues(uint8(subtype), firstValue, secondValue)
	broadcastInformToActivePlayers(s, packet[:])
}
