package legacy

/*
#include "GAME1.h"
*/
import "C"

//export sub_40AA00
func sub_40AA00() C.int { return C.int(eliminationGraceElapsedNative_40AA00()) }

//export sub_40AA20
func sub_40AA20() C.int { return C.int(eliminationDeathStatusReportedNative_40AA20()) }

//export sub_40AA30
func sub_40AA30(value C.int) C.int {
	return C.int(setEliminationDeathStatusReportedNative_40AA30(int32(value)))
}

//export sub_40AA40
func sub_40AA40() C.int { return C.int(suddenDeathPlayerThresholdNative_40AA40()) }

//export sub_40AA60
func sub_40AA60(value C.int) C.int { return C.int(setMatchReentryAllowed_40AA60(int32(value))) }

//export sub_40E090
func sub_40E090() { enableWOLServiceCalls_40E090() }
