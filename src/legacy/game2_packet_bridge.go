package legacy

/*
#include "game2_packet_bridge.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

//export nox_game2_decode_native_object
func nox_game2_decode_native_object(player, op C.int, data *C.uchar, size C.int) C.int {
	if op < 0 || op > 255 || data == nil || size < 0 {
		return -1
	}
	packet := unsafe.Slice((*byte)(unsafe.Pointer(data)), int(size))
	return C.int(clientNativeObjectPacket(ntype.PlayerInd(player), netmsg.Op(op), packet))
}
