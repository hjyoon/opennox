package legacy

/*
#include "GAME3_2.h"
#include <stdint.h>
_Static_assert(sizeof(int)==4 && sizeof(long long)==8, "timer public ABI widths");
typedef int (*timer_notify_native_fn_40a1f0)(int,int);
_Static_assert(_Generic(&nox_xxx_netTimerStatus_4D8F50,timer_notify_native_fn_40a1f0:1,default:0), "actual raw Notify int(int,int)");
*/
import "C"

//export sub_40A1F0
func sub_40A1F0(argument C.int) C.int {
	return C.int(setMatchTimerEnabledNative_40A1F0(int32(argument)))
}

//export sub_40A230
func sub_40A230() C.int { return C.int(matchTimerRemainingMillisNative_40A230()) }

//export sub_40A250
func sub_40A250() C.longlong { return C.longlong(resetMatchTimerDeadlineFromModeLimitNative_40A250()) }

//export sub_40A310
func sub_40A310(argument C.int) C.longlong {
	return C.longlong(setMatchTimerDeadlineFromRemainingMillisNative_40A310(int32(argument)))
}
