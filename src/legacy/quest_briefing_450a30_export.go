package legacy

/*
#include "quest_briefing_450a30.h"
#include "cgo_const.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "common__strman.h"
*/
import "C"

import "unsafe"

//export nox_client_showQuestBriefing_450A30
func nox_client_showQuestBriefing_450A30(packet *C.nox_cgo_const_uchar, show C.int) C.int {
	return C.int(questStartBriefingCall450A30((*byte)(unsafe.Pointer(packet)), int32(show)))
}

func questStartBriefingCEntry450A30(packet *byte, show int32) int32 {
	return int32(C.nox_client_showQuestBriefing_450A30((*C.uchar)(unsafe.Pointer(packet)), C.int(show)))
}
