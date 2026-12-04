package legacy

/*
#include "GAME1_2.h"
#include "GAME2_2.h"

*/
import "C"

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_copyServerIPAndPort_431790
func nox_xxx_copyServerIPAndPort_431790(addr *C.char) *C.char {
	if addr == nil {
		return nil
	}
	dst := memmap.PtrT[[23]C.char](0x5D4594, clientServerEndpointOffset_699240)
	for i := range dst {
		value := *(*C.char)(unsafe.Add(unsafe.Pointer(addr), i))
		if value == 0 {
			clear(dst[i:])
			break
		}
		dst[i] = value
	}
	return &dst[0]
}

//export nox_client_setConnError_43AFA0
func nox_client_setConnError_43AFA0(code C.int) {
	SetLobbyJoinError_69B36C(int(code))
	sub_43AF90(LobbyJoinShowError)
}

//export nox_client_getServerAddr_43B300
func nox_client_getServerAddr_43B300() C.uint {
	addr := SelectedLobbyIPv4_43B300().As4()
	return C.uint(binary.NativeEndian.Uint32(addr[:]))
}

//export nox_client_getServerPort_43B320
func nox_client_getServerPort_43B320() C.int { return C.int(SelectedLobbyPort_43B320()) }

//export sub_43B340
func sub_43B340() C.int {
	if server := selectedLegacyServer(); server != nil {
		return C.int(server.Flags())
	}
	return 0
}

//export sub_43B460
func sub_43B460() C.int {
	C.sub_438370()
	legacyPointers.wolWindowAnimation.fnc_done_out = (*[0]byte)(C.sub_43B490)
	nox_xxx_wnd_46C6E0(wolWindows.serverInfo)
	return C.int(nox_xxx_wnd_46ABB0_go(wolWindows.mapPanel, 0))
}

//export sub_43B490
func sub_43B490() C.int {
	if nox_game_getStateCode_43BE10() == 1700 {
		return C.sub_438330()
	}
	nox_window_set_hidden(wolWindows.root, 1)
	nox_window_set_hidden(wolWindows.serverInfo, 1)
	C.nox_client_setCursorType_477610(0)
	return 1
}
