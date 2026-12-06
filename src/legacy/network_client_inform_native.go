package legacy

/*
#include "client__network__inform.h"
#include <string.h>
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_client_handlePacketInformSized_4C9BF0
func nox_client_handlePacketInformSized_4C9BF0(data *C.uint8_t, size C.int) C.int {
	if data == nil || size < 0 {
		return 0
	}
	return C.int(receiveClientInform_4C9BF0(unsafe.Slice((*byte)(unsafe.Pointer(data)), int(size))))
}

//export nox_client_handlePacketInform_4C9BF0
func nox_client_handlePacketInform_4C9BF0(data *C.uint8_t) C.int {
	if data == nil {
		return 0
	}
	subtype := *(*byte)(unsafe.Add(unsafe.Pointer(data), server.InformSubtypeOffset))
	if int(subtype) >= len(clientInformPacketSizes) {
		return 0
	}
	size := C.int(clientInformPacketSizes[subtype])
	if subtype == server.InformSign {
		key := (*C.char)(unsafe.Add(unsafe.Pointer(data), server.InformSignKeyOffset))
		size = C.int(C.strlen(key)) + server.InformSignKeyOffset + 1
	}
	return nox_client_handlePacketInformSized_4C9BF0(data, size)
}
