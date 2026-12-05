package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guirank.h"

*/
import "C"

//export sub_46F060
func sub_46F060(win *C.nox_window, event C.int, arg1, arg2 C.uintptr_t) C.int { return 0 }

//export nox_xxx_Proc_46F070
func nox_xxx_Proc_46F070(win *C.nox_window, event C.int, arg1, arg2 C.uintptr_t) C.int { return 0 }

//export sub_46FAE0
func sub_46FAE0() {
	clientRankDrawHighlight()
}

//export sub_46FE60
func sub_46FE60(id C.int) C.uchar {
	return C.uchar(clientRankTeamIndex(int32(id)))
}

//export sub_46FEB0
func sub_46FEB0(index C.uchar) C.uchar {
	return C.uchar(clientRankTeamColor(byte(index)))
}

//export sub_46FEE0
func sub_46FEE0() C.char {
	return C.char(clientRankLocalPosition())
}

//export sub_46FF70
func sub_46FF70(score C.int) C.char {
	return C.char(clientRankTeamPosition(int32(score)))
}

//export sub_470580
func sub_470580() C.int {
	return C.int(clientRankIsVisible())
}

//export sub_4705B0
func sub_4705B0() {
	clientRankSetModeClosed()
}

//export sub_4705F0
func sub_4705F0(flagState, flagMaterialIndex C.char, carrierNetCode C.short) C.char {
	return C.char(updateRankFlagCarrier_4705F0(byte(flagState), byte(flagMaterialIndex), int16(carrierNetCode)))
}

//export sub_470650
func sub_470650(ballState C.char, carrierNetCode C.short) C.char {
	return C.char(updateRankBallCarrier_470650(byte(ballState), int16(carrierNetCode)))
}

//export sub_470680
func sub_470680() C.int {
	ClearRankObjectiveCarriers_470680()
	return 0
}

//export sub_4706A0
func sub_4706A0() C.int {
	return C.int(clientRankHasMode())
}
