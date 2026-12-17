package legacy

/*
#include "defs.h"
#include "GAME3_2.h"
#include "GAME3_3.h"

*/
import "C"

//export sub_4D71F0
func sub_4D71F0() C.uint {
	return C.uint(GetServer().S().QuestExitTimeout4D71F0(questWarpGateRuntime4D71F0()))
}

//export sub_4D7480
func sub_4D7480(obj *nox_object_t) {
	LeaveQuestWarpGate_4D7480(asObjectS(obj))
}

//export sub_4D7520
func sub_4D7520(enabled C.int) C.char {
	return C.char(setQuestWarpEnabled_4D7520(int32(enabled)))
}

//export sub_4D75E0
func sub_4D75E0() C.int {
	return C.int(questWarpEnabled_4D75E0())
}

//export nox_server_checkWarpGate_4D7600
func nox_server_checkWarpGate_4D7600() {
	Nox_server_checkWarpGate_4D7600()
}
