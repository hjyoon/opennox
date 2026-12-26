package legacy

/*
#include "GAME3_2.h"
#include "GAME5_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/discover"
)

//export nox_server_makeServerInfoPacket_554040
func nox_server_makeServerInfoPacket_554040(src *C.nox_cgo_const_char, size C.int, dst *C.char) C.uint {
	if size < serverDiscoveryRequestSize || src == nil || dst == nil {
		return 0
	}
	request := unsafe.Slice((*byte)(unsafe.Pointer(src)), serverDiscoveryRequestSize)
	info := serverDiscoveryInfo554040(activeGameSettingsWorld(), binary.LittleEndian.Uint32(request[serverDiscoveryTokenOffset:]))
	if info == nil {
		return 0
	}
	output := unsafe.Slice((*byte)(unsafe.Pointer(dst)), discover.ServerInfoHeaderSize+info.EncodeSize())
	return C.uint(discover.EncodeServerInfo_554040(output, info))
}

//export sub_554290
func sub_554290() C.uint { return C.uint(MinimumRemotePlayerLatency_554290()) }

//export sub_554300
func sub_554300() C.int { return C.int(int32(AverageRemotePlayerLatency_554300())) }
