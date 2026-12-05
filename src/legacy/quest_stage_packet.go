package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
)

func sendQuestStage4D7450(recipient int32, word uint16) int32 {
	packet := [4]byte{byte(netmsg.MSG_GAUNTLET), 29, byte(word), byte(word >> 8)}
	return enqueueImportantPacket_4E5030(recipient, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 1, server.ImportantPacketUnsequenced)
}
