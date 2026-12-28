package legacy

import (
	"github.com/opennox/libs/log"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

var guiLog = log.New("gui")

func init() {
	gui.RegisterState(client.StateOptions, "Options", func() bool {
		return showOptionsAnimation() != 0
	})
	gui.RegisterState(client.StateClassSelect, "ClassSelect", func() bool {
		return showCharacterClass_4A4840() != 0
	})
	gui.RegisterState(client.StateColorSelect, "ColorSelect", func() bool {
		return showCharacterColor() != 0
	})
	showServerList := func() bool {
		if ShowServerBrowser_4379F0 != nil {
			return showServerBrowserAnimation_4379F0() != 0
		}
		return showGameSelectionStateFallback()
	}
	gui.RegisterState(client.StateServerList, "ServerList", showServerList)
	gui.RegisterState(client.StateServerListDirect, "StateXxx", showServerList)
}

func showCurrentMenuState_43C0A0() int32 {
	return int32(bool2int(GetClient().GameStateSwitch()))
}

func showOptionsAnimation() int32 {
	if NoxGameShowOptionsNative == nil {
		return 0
	}
	return int32(NoxGameShowOptionsNative())
}

func showServerBrowserAnimation_4379F0() int32 {
	if ShowServerBrowser_4379F0 == nil {
		return 0
	}
	return int32(ShowServerBrowser_4379F0())
}

func playQueuedMoviesAfterMenuSlide_4A2200() int32 {
	if err := GetClient().DrawGeneral(false); err != nil {
		guiLog.Println(err)
		return 0
	}
	return 1
}

func dispatchMenuEscape_4A18E0(win *gui.Window, event int, first, second uintptr) uintptr {
	return uintptr(HandleMenuEscape_4A18E0(win, event, int(first), int(second)))
}
