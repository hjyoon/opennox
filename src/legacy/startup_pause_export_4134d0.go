package legacy

/*
#include <stdint.h>
#include "cgo_const.h"
#include "GAME1.h"
*/
import "C"
import "unsafe"

//export sub_4134D0
func sub_4134D0() C.int { return C.int(initStartupPauseState_4134D0()) }

//export sub_4137E0
func sub_4137E0() { resumeStartupMusic_4137E0() }

//export sub_413890
func sub_413890() *C.char { return (*C.char)(legacyCDInstallPath_413890()) }

//export sub_4138E0
func sub_4138E0(a C.int) { pauseOnFocusLoss_4138E0(int32(a)) }

//export sub_413900
func sub_413900(a C.int) { restorePauseOnFocusGain_413900(int32(a)) }

//export sub_413920
func sub_413920() C.int { return C.int(registerPauseFocusCallbacks_413920()) }

//export sub_4139B0
func sub_4139B0() C.int { return C.int(isTimedCoopPauseActive_4139B0()) }

//export sub_413F60
func sub_413F60(a, b *C.nox_cgo_const_void) C.int {
	return C.int(compareMemDumpCounts_413F60(unsafe.Pointer(a), unsafe.Pointer(b)))
}

func startupPauseCallback4134D0(kind uint32) unsafe.Pointer {
	if kind == 1 {
		return unsafe.Pointer(C.sub_413900)
	}
	return unsafe.Pointer(C.sub_4138E0)
}
