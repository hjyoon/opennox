package legacy

/*
#include "GAME1.h"
*/
import "C"

//export sub_40A180
func sub_40A180(value C.short) C.uchar {
	return C.uchar(gameModeTimeLimitMinutes_40A180(int16(value)))
}

//export sub_40A220
func sub_40A220() C.int {
	return C.int(matchTimerEnabledNative_40A220())
}

//export sub_40A3C0
func sub_40A3C0(value C.uint) C.uint {
	return C.uint(setDefaultServerPort_40A3C0(uint32(value)))
}

//export sub_40A6A0
func sub_40A6A0(value C.int) C.int {
	return C.int(setLatencyCompensationReportPendingNative_40A6A0(int32(value)))
}

//export sub_40A6B0
func sub_40A6B0() C.int {
	return C.int(latencyCompensationReportPendingNative_40A6B0())
}

//export sub_40A710
func sub_40A710(value C.int) C.int {
	return C.int(defaultServerUpdateRate_40A710(int32(value)))
}
