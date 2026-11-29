package legacy

/*
#include "GAME1_1.h"
*/
import "C"

//export sub_41E370
func sub_41E370() C.int { return C.int(clearClientReconnect()) }

//export nox_xxx_reconAttempt_41E390
func nox_xxx_reconAttempt_41E390() C.int { return C.int(tryClientReconnect()) }

//export nox_xxx_reconStart_41E400
func nox_xxx_reconStart_41E400() { startClientReconnect() }

//export sub_41E470
func sub_41E470() C.int { return C.int(retryClientReconnect()) }

//export sub_41E4B0
func sub_41E4B0(value C.int) C.int {
	Sub_41E4B0(int(value))
	return value
}
