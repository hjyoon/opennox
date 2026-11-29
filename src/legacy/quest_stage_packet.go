package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
)

func sendQuestStage4D7450(recipient int32, word uint16) int32 {
	packet := [4]byte{byte(netmsg.MSG_GAUNTLET), 29, byte(word), byte(word >> 8)}
	return sendImportantPacketNative(recipient, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 1, 0)
}
