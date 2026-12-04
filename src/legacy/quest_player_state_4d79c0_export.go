package legacy

/*
#include "defs.h"
*/
import "C"

//export sub_4D79C0
func sub_4D79C0(unit *nox_object_t) C.int {
	return C.int(questPlayerStateRemove4D79C0(asObjectS(unit)))
}

//export sub_4D7A60
func sub_4D7A60(index C.int) C.int {
	return C.int(questPlayerStateMark4D7A60(int(index)))
}

//export sub_4D7A80
func sub_4D7A80() C.int {
	return C.int(questPlayerStateExpire4D7A80())
}

//export sub_4D7B40
func sub_4D7B40() C.int {
	return C.int(questPlayerStateClear4D7B40())
}

//export nox_xxx_netSendInterestingId_4D7BE0
func nox_xxx_netSendInterestingId_4D7BE0(unit *nox_object_t) C.int {
	GetServer().S().HideCampingMarker_4D7BE0(asObjectS(unit))
	return 0
}

//export sub_4D7E50
func sub_4D7E50(unit *nox_object_t) C.int {
	GetServer().S().ResetPlayerCamping_4D7E50(asObjectS(unit))
	return 0
}

//export sub_4D7EA0
func sub_4D7EA0() C.int {
	GetServer().S().ResetAllPlayerCamping_4D7EA0()
	return 0
}

//export sub_4D9D20
func sub_4D9D20(recipient C.int, unit *nox_object_t) C.int {
	return C.int(GetServer().S().QuestNotifyPlayer4D9D20(int(recipient), asObjectS(unit)))
}
