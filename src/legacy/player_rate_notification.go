package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_netNotifyRate_4D7F10(player ntype.PlayerInd) {
	sendPlayerRate4D7F10(int32(player))
}

// SendPlayerRateInWorld_4D7F10 announces the joining match's update rate.
func SendPlayerRateInWorld_4D7F10(world *server.Server, player ntype.PlayerInd) {
	if usesSharedMapState(world) {
		sendPlayerRate4D7F10(int32(player))
		return
	}
	sendServerUpdateRatePacketInWorld_4D7F10(world, int32(player))
}

func encodeUpdateRatePacket_4D7F10(rate uint32) [2]byte {
	return [2]byte{byte(netmsg.MSG_RATE_CHANGE), byte(rate)}
}

func sendPlayerRate4D7F10(player int32) int32 {
	packet := encodeUpdateRatePacket_4D7F10(ServerUpdateRate_40A6C0())
	return enqueueImportantPacket_4E5030(player, packet[:], nil, 1, server.ImportantPacketSequenced)
}
