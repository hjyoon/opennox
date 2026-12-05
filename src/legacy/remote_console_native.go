package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export sub_4D11A0
func sub_4D11A0() { InitRemoteConsoleGrants_4D11A0() }

//export sub_4D11D0
func sub_4D11D0() { ClearRemoteConsoleGrants_4D11D0() }

//export sub_4D1210
func sub_4D1210(playerIndex C.int) { GrantRemoteConsoleAccess_4D1210(int(playerIndex)) }

//export sub_4D1250
func sub_4D1250(playerIndex C.int) *C.int {
	return (*C.int)(unsafe.Pointer(revokeRemoteConsoleAccess_4D1250(int32(playerIndex))))
}

//export sub_4D12A0
func sub_4D12A0(playerIndex C.int) C.int {
	return C.int(HasRemoteConsoleAccess_4D12A0(int(playerIndex)))
}
