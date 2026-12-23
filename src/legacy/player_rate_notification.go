package legacy

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_netNotifyRate_4D7F10(player ntype.PlayerInd) {
	sendPlayerRate4D7F10(int32(player))
}

func sendPlayerRate4D7F10(player int32) int32 {
	packet := [2]byte{0xec, byte(serverUpdateRate_40A6C0())}
	return enqueueImportantPacket_4E5030(player, packet[:], nil, 1, server.ImportantPacketSequenced)
}
