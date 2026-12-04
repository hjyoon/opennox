package legacy

/*
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__shell__noxworld.h"
#include "client__shell__selchar.h"
#include "client__shell__mainmenu.h"
int winMainMenuAnimOutStartFnc();
int winMainMenuAnimOutDoneFnc();
int nox_client_drawGeneralCallback_4A2200();
int nox_game_showGameSel_native();
*/
import "C"
import (
	"unsafe"
)

//export winMainMenuAnimOutStartFnc
func winMainMenuAnimOutStartFnc() int32 { return int32(StartMainMenuSlideOut_4A1D40()) }

//export sub_44E320
func sub_44E320() { FinishBriefingFadeIn_44E320() }

//export winMainMenuAnimOutDoneFnc
func winMainMenuAnimOutDoneFnc() int32 { return int32(FinishMainMenuSlideOut_4A1D80()) }

//export sub_4A24C0
func sub_4A24C0(a1_cgo int32) int32 {
	hidden := int(a1_cgo)
	return int32(SetMainMenuLoadingTextHidden_4A24C0(hidden))
}

//export nox_game_showMainMenu_4A1C00
func nox_game_showMainMenu_4A1C00() int32 { return int32(ShowMainMenu_4A1C00()) }

//export sub_43BE40
func sub_43BE40(a1_cgo int32) { state := int(a1_cgo); SetMenuAnimationState_43BE40(state) }

//export sub_43BE30
func sub_43BE30() int32 { return int32(MenuAnimationState_43BE30()) }

//export sub_4A18E0
func sub_4A18E0(win unsafe.Pointer, event int32, first, second uintptr) uintptr {
	return dispatchMenuEscape_4A18E0(AsWindowP(win), int(event), first, second)
}

//export nox_client_drawGeneralCallback_4A2200
func nox_client_drawGeneralCallback_4A2200() int32 { return drawGeneralAnimation_4A2200() }

func DrawGeneralCallback_4A2200() unsafe.Pointer {
	return unsafe.Pointer(C.nox_client_drawGeneralCallback_4A2200)
}

func ShowServerBrowserCallback_4379F0() unsafe.Pointer {
	return unsafe.Pointer(C.nox_game_showGameSel_native)
}

//export nox_game_showGameSel_native
func nox_game_showGameSel_native() int32 { return showServerBrowserAnimation_4379F0() }

func Get_nox_game_showSelChar_4A4DB0() unsafe.Pointer {
	return C.nox_game_showSelChar_4A4DB0
}
func Get_nox_game_showSelClass_4A4840() unsafe.Pointer {
	return C.nox_game_showSelClass_4A4840
}
func MainMenuSlideOutStartCallback_4A1D40() unsafe.Pointer {
	return C.winMainMenuAnimOutStartFnc
}
func MainMenuSlideOutDoneCallback_4A1D80() unsafe.Pointer {
	return C.winMainMenuAnimOutDoneFnc
}
