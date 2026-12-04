package legacy

/*
#include "GAME3_1.h"
*/
import "C"

import "unsafe"

func init() { voteOverlayDrawC = unsafe.Pointer(C.sub_4C3410) }

//export sub_4C3390
func sub_4C3390() C.int { return C.int(InitVoteIndicator_4C3390()) }

//export sub_4C3410
func sub_4C3410(win *nox_window, draw unsafe.Pointer) C.int {
	return C.int(drawVoteIndicator_4C3410(asWindow(win), nil))
}

//export sub_4C3460
func sub_4C3460(hidden C.int) C.int { return C.int(setClientVoteOverlayHidden(hidden != 0)) }

//export sub_4C34A0
func sub_4C34A0() C.int { return C.int(destroyClientVoteOverlay()) }
