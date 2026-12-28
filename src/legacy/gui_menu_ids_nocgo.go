//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var menuCallbackTokens [11]byte

func init() {
	gui.RegisterAnimationProcC(ShowCurrentMenuStateCallback_43C0A0(), showCurrentMenuState_43C0A0)
	gui.RegisterAnimationProcC(Get_nox_game_showOptions_4AA6B0(), showOptionsAnimation)
	gui.RegisterAnimationProcC(ShowMainMenuCallback_4A1C00(), func() int32 { return int32(ShowMainMenu_4A1C00()) })
	gui.RegisterAnimationProcC(ShowServerBrowserCallback_4379F0(), showServerBrowserAnimation_4379F0)
	gui.RegisterAnimationProcC(Get_nox_game_showSelChar_4A4DB0(), func() int32 { return int32(ShowCharacterSelection_4A4DB0()) })
	gui.RegisterAnimationProcC(GetCharacterSelectionSlideOutCallback_4A50A0(), func() int32 { return int32(StartCharacterSelectionSlideOut_4A50A0()) })
	gui.RegisterAnimationProcC(GetCharacterSelectionSlideOutDoneCallback_4A50D0(), func() int32 { return int32(FinishCharacterSelectionSlideOut_4A50D0()) })
	gui.RegisterAnimationProcC(MainMenuSlideOutStartCallback_4A1D40(), func() int32 { return int32(StartMainMenuSlideOut_4A1D40()) })
	gui.RegisterAnimationProcC(MainMenuSlideOutDoneCallback_4A1D80(), func() int32 { return int32(FinishMainMenuSlideOut_4A1D80()) })
	gui.RegisterAnimationProcC(DrawGeneralCallback_4A2200(), playQueuedMoviesAfterMenuSlide_4A2200)
	gui.RegisterWindowProcC(MenuEscapeCallback_4A18E0(), dispatchMenuEscape_4A18E0)
}

func ShowCurrentMenuStateCallback_43C0A0() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[0])
}

func Get_nox_game_showOptions_4AA6B0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[1]) }

func ShowMainMenuCallback_4A1C00() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[2]) }

func ShowServerBrowserCallback_4379F0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[3]) }

func Get_nox_game_showSelChar_4A4DB0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[4]) }

func GetCharacterSelectionSlideOutCallback_4A50A0() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[5])
}

func GetCharacterSelectionSlideOutDoneCallback_4A50D0() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[6])
}

func MainMenuSlideOutStartCallback_4A1D40() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[7])
}

func MainMenuSlideOutDoneCallback_4A1D80() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[8])
}

func DrawGeneralCallback_4A2200() unsafe.Pointer {
	return unsafe.Pointer(&menuCallbackTokens[9])
}

func MenuEscapeCallback_4A18E0() unsafe.Pointer { return unsafe.Pointer(&menuCallbackTokens[10]) }

func showGameSelectionStateFallback() bool { return false }
