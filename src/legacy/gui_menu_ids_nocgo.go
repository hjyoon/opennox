//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var menuCallbackTokens [11]byte

func init() {
	gui.RegisterAnimationProcC(Get_nox_game_switchStates_43C0A0(), switchMenuState)
	gui.RegisterAnimationProcC(Get_nox_game_showOptions_4AA6B0(), showOptionsAnimation)
	gui.RegisterAnimationProcC(Get_nox_game_showMainMenu_4A1C00(), func() int32 { return int32(Nox_game_showMainMenu_4A1C00()) })
	gui.RegisterAnimationProcC(Get_nox_game_showGameSel_4379F0(), showGameSelectionAnimation)
	gui.RegisterAnimationProcC(Get_nox_game_showSelChar_4A4DB0(), func() int32 { return int32(ShowCharacterSelection_4A4DB0()) })
	gui.RegisterAnimationProcC(GetCharacterSelectionSlideOutCallback_4A50A0(), func() int32 { return int32(StartCharacterSelectionSlideOut_4A50A0()) })
	gui.RegisterAnimationProcC(GetCharacterSelectionSlideOutDoneCallback_4A50D0(), func() int32 { return int32(FinishCharacterSelectionSlideOut_4A50D0()) })
	gui.RegisterAnimationProcC(Get_winMainMenuAnimOutStartFnc(), func() int32 { return int32(WinMainMenuAnimOutStartFnc()) })
	gui.RegisterAnimationProcC(Get_winMainMenuAnimOutDoneFnc(), func() int32 { return int32(WinMainMenuAnimOutDoneFnc()) })
	gui.RegisterAnimationProcC(Get_nox_client_drawGeneralCallback_4A2200(), drawGeneralAnimation)
	gui.RegisterWindowProcC(Get_sub_4A18E0(), menuWindowProc)
}

func Get_nox_game_switchStates_43C0A0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[0]) }

func Get_nox_game_showOptions_4AA6B0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[1]) }

func Get_nox_game_showMainMenu_4A1C00() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[2]) }

func Get_nox_game_showGameSel_4379F0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[3]) }

func Get_nox_game_showSelChar_4A4DB0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[4]) }

func GetCharacterSelectionSlideOutCallback_4A50A0() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[5])
}

func GetCharacterSelectionSlideOutDoneCallback_4A50D0() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[6])
}

func Get_winMainMenuAnimOutStartFnc() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[7]) }

func Get_winMainMenuAnimOutDoneFnc() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[8]) }

func Get_nox_client_drawGeneralCallback_4A2200() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[9])
}

func Get_sub_4A18E0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[10]) }

func showGameSelectionStateFallback() bool { return false }
