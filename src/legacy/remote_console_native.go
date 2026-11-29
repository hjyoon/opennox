package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export sub_4D11A0
func sub_4D11A0() { Sub_4D11A0() }

//export sub_4D11D0
func sub_4D11D0() { Sub_4D11D0() }

//export sub_4D1210
func sub_4D1210(playerIndex C.int) { grantRemoteConsole(int32(playerIndex)) }

//export sub_4D1250
func sub_4D1250(playerIndex C.int) *C.int {
	return (*C.int)(unsafe.Pointer(revokeRemoteConsole(int32(playerIndex))))
}

//export sub_4D12A0
func sub_4D12A0(playerIndex C.int) C.int { return C.int(Sub_4D12A0(int(playerIndex))) }
