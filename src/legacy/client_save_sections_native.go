package legacy

/*
#include "GAME1_1.h"
#include "GAME3_3.h"
*/
import "C"

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export sub_41C280
func sub_41C280(arg unsafe.Pointer) C.int {
	return C.int(bool2int(saveClientGUISection(cryptfile.Global(), arg) == nil))
}

//export sub_41C780
func sub_41C780(_ C.int) C.int {
	return C.int(bool2int(Sub_41C780(cryptfile.Global()) == nil))
}

//export sub_41B3B0
func sub_41B3B0() C.int {
	var count C.int
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			count += C.int(inventoryGridCell(row, column).field_140)
		}
	}
	return count
}

//export nox_xxx_netSavePlayer_41CE00
func nox_xxx_netSavePlayer_41CE00() C.int {
	packet := [3]byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(clientPlayerNetCode))
	nox_xxx_netClientSend2_4E53C0(31, C.nox_important_payload_t(unsafe.Pointer(&packet[0])), C.int(len(packet)), nil, 1)
	return 1
}

//export sub_41D1A0
func sub_41D1A0(value C.int) C.int {
	*memmap.PtrInt32(0x5D4594, 527720) = int32(value)
	return value
}

//export sub_41D1B0
func sub_41D1B0() C.int {
	return C.int(memmap.Int32(0x5D4594, 527720))
}
