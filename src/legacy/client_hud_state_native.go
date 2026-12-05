package legacy

/*
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "client__gui__guiquit.h"
*/
import "C"

//export sub_42EB90
func sub_42EB90(value C.int) C.int {
	SetDeferredEscapeRequest_42EB90(int(value))
	return value
}

//export sub_42EBA0
func sub_42EBA0() C.int {
	return C.int(DeferredEscapeRequest_42EBA0())
}

//export sub_436550
func sub_436550() C.int { return C.int(bool2int(progressOverlayVisible_436550())) }

//export sub_437100
func sub_437100() { SyncClientHUDVisibility_437100() }

//export nox_xxx_playerAnimCheck_4372B0
func nox_xxx_playerAnimCheck_4372B0() C.int { return C.int(Nox_xxx_playerAnimCheck_4372B0()) }
