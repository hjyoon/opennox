package legacy

/*
#include "GAME1_1.h"
*/
import "C"

//export sub_41E370
func sub_41E370() C.int { return C.int(clearWOLReconnect_41E370()) }

//export nox_xxx_reconAttempt_41E390
func nox_xxx_reconAttempt_41E390() C.int { return C.int(attemptWOLReconnect_41E390()) }

//export nox_xxx_reconStart_41E400
func nox_xxx_reconStart_41E400() { startWOLReconnect_41E400() }

//export sub_41E470
func sub_41E470() C.int { return C.int(scheduleWOLReconnectRetry_41E470()) }

//export sub_41E4B0
func sub_41E4B0(value C.int) C.int {
	SetWOLReconnectExpired_41E4B0(int(value))
	return value
}
