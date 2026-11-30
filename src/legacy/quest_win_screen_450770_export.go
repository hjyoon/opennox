package legacy

/*
#include "quest_win_screen_450770.h"
#include "cgo_const.h"
#include "client__gui__window.h"
#include "common__strman.h"
#include "GAME1.h"
#include "GAME2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_clientQuestWinScreen_450770
func nox_xxx_clientQuestWinScreen_450770(packet *C.nox_cgo_const_uchar) C.int {
	return C.int(questWinCall450770((*byte)(unsafe.Pointer(packet))))
}

func questWinCEntry450770(packet *byte) int32 {
	return int32(C.nox_xxx_clientQuestWinScreen_450770((*C.uchar)(unsafe.Pointer(packet))))
}
