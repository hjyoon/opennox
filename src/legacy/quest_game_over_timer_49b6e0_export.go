package legacy

/*
#include "client__gui__guiggovr.h"
#include "client__gui__window.h"
#include "common__strman.h"
#include "GAME2_1.h"
#include "noxstring.h"
*/
import "C"

//export nox_client_questGameOverTimer_native_49B6E0
func nox_client_questGameOverTimer_native_49B6E0() C.int {
	return C.int(questGameOverTimerCall49B6E0())
}

func questGameOverTimerCEntry49B6E0() int32 {
	return int32(C.sub_49B6E0())
}
