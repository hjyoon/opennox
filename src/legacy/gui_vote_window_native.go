package legacy

/*
#include "GAME1_2.h"
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "client__gui__guivote.h"
#include "noxstring.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() { voteWindowEventProcC_48D0A0 = unsafe.Pointer(C.nox_xxx_guiKick_48D0A0) }

//export nox_xxx_showObserverWindow_48CA70
func nox_xxx_showObserverWindow_48CA70(hidden C.int) C.int {
	return C.int(setStatusHidden(observerStatusIcon_6F7C84, hidden != 0))
}

//export nox_xxx_cliToggleObsWindow_4357A0
func nox_xxx_cliToggleObsWindow_4357A0() C.int { return C.int(updateObserverStatusIcon_4357A0()) }

//export sub_48CAD0
func sub_48CAD0() C.int { return C.int(closeClientVoteWindow_48CAD0()) }

//export sub_48D000_initGuiKick
func sub_48D000_initGuiKick() C.int { return C.int(InitVoteWindow_48D000()) }

//export nox_xxx_guiKick_48D0A0
func nox_xxx_guiKick_48D0A0(win *nox_window, event C.int, control *nox_window, eventArg C.uintptr_t) C.int {
	return C.int(handleClientVoteWindowEvent_48D0A0(int(event), asWindow(control)))
}

//export sub_48D120
func sub_48D120() C.int { return C.int(submitPlayerVoteSelection_48D120()) }

//export nox_xxx_voteSend_48D260
func nox_xxx_voteSend_48D260(name *wchar2_t) C.int {
	return C.int(sendPlayerVote((*uint16)(unsafe.Pointer(name)), server.VotePacketWithdrawKick))
}

//export nox_xxx_netSendRenameMb_48D2D0
func nox_xxx_netSendRenameMb_48D2D0(name *wchar2_t) C.int {
	return C.int(sendPlayerVote((*uint16)(unsafe.Pointer(name)), server.VotePacketSubmitKick))
}

//export sub_48D3B0
func sub_48D3B0() C.int { return C.int(sendQuestResetVote(server.VotePacketSubmitQuestReset)) }

//export nox_xxx_clientVote_48D3E0
func nox_xxx_clientVote_48D3E0() C.int {
	return C.int(sendQuestResetVote(server.VotePacketWithdrawQuestReset))
}

//export sub_48D340
func sub_48D340() C.int { return C.int(submitClientResetVote_48D340()) }

//export sub_48D410
func sub_48D410() C.uintptr_t { return C.uintptr_t(submitClientVoteTopic_48D410()) }

//export sub_48D450
func sub_48D450() C.int { DestroyVoteWindow_48D450(); return 0 }

//export sub_48D4A0
func sub_48D4A0() C.int { resetClientQuestVoteChoice_48D4A0(); return 0 }

//export sub_48D4B0
func sub_48D4B0(mode C.int) C.int { return C.int(applyVoteIndicatorMode_48D4B0(int32(mode))) }

//export sub_48CB10
func sub_48CB10(mode C.int) C.uintptr_t { return C.uintptr_t(openClientVoteWindow_48CB10(int32(mode))) }
