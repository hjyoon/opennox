package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

func Nox_xxx_netNotifyRate_4D7F10(player ntype.PlayerInd) {
	sendPlayerRate4D7F10(int32(player))
}

func sendPlayerRate4D7F10(player int32) int32 {
	packet := [2]byte{0xec, byte(serverUpdateRate_40A6C0())}
	return sendImportantPacketNative(player, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 1, 1)
}
