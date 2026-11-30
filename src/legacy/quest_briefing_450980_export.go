package legacy

/*
#include "quest_briefing_450980.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

//export nox_client_showQuestBriefing2_450980
func nox_client_showQuestBriefing2_450980(packet *C.nox_cgo_const_uchar, show C.int) C.int {
	return C.int(questStageBriefingCall450980((*byte)(unsafe.Pointer(packet)), int32(show)))
}

func questStageBriefingCEntry450980(packet *byte, show int32) int32 {
	return int32(C.nox_client_showQuestBriefing2_450980((*C.uchar)(unsafe.Pointer(packet)), C.int(show)))
}
