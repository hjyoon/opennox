package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "client__shell__optsback.h"
#include "client__gui__servopts__guiserv.h"
#include "client__shell__noxworld.h"
#include "client__gui__guicon.h"
#include "client__gui__guibook.h"
#include "client__gui__guisave.h"
#include "client__shell__selchar.h"
#include "client__shell__mainmenu.h"
*/
import "C"
import (
	"unsafe"
)

var _ = [1]struct{}{}[unsafe.Sizeof(C.nox_screenParticle{})-unsafe.Sizeof(ScreenParticle{})]

type nox_screenParticle = C.nox_screenParticle

//export sub_4A1BE0
func sub_4A1BE0(a1_cgo int32) int32 {
	a1 := int(a1_cgo)
	return int32(SetOptionsBackEnabled_4A1BE0(a1))
}

//export sub_41E300
func sub_41E300(a1_cgo int32) int32 { a1 := int(a1_cgo); return int32(ChangeWOLState_41E300(a1)) }

//export sub_4A50A0
func sub_4A50A0() int32 { return int32(StartCharacterSelectionSlideOut_4A50A0()) }

//export sub_4A50D0
func sub_4A50D0() int32 { return int32(FinishCharacterSelectionSlideOut_4A50D0()) }

//export nox_client_resetScreenParticles_431510
func nox_client_resetScreenParticles_431510() { ResetScreenParticles_431510() }

//export sub_46D6F0
func sub_46D6F0() int32 { return int32(HideCampaignSaveWindow_46D6F0()) }

//export sub_413A00
func sub_413A00(a1_cgo int32) { a1 := int(a1_cgo); SetCoopPaused_413A00(a1) }

//export sub_44A400
func sub_44A400() { DismissActiveDialog_44A400() }

//export nox_game_showSelChar_4A4DB0
func nox_game_showSelChar_4A4DB0() int32 { return int32(ShowCharacterSelection_4A4DB0()) }

//export nox_savegame_sub_46D580
func nox_savegame_sub_46D580() { ShowCampaignSaveWindow_46D580() }

//export sub_450580
func sub_450580() { FinishBriefingPlayback_450580() }

//export sub_4DB170
func sub_4DB170(a1_cgo int32, a2 unsafe.Pointer, a3_cgo int32) {
	a1 := int(a1_cgo)
	a3 := int(a3_cgo)
	SetCoopSaveRequest_4DB170(a1 != 0, a2, a3)
}

func MenuEscapeCallback_4A18E0() unsafe.Pointer {
	return C.sub_4A18E0
}
func GetCharacterSelectionSlideOutCallback_4A50A0() unsafe.Pointer {
	return C.sub_4A50A0
}
func GetCharacterSelectionSlideOutDoneCallback_4A50D0() unsafe.Pointer {
	return C.sub_4A50D0
}
