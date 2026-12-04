package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func resetWOLWindowConnection() {
	GetClient().Cli().GUI.Focus(wolWindowStorage.root)
	if MenuAnimationState_43BE30() == 0 || memmap.Uint32(0x5D4594, 815084) == 0 {
		DismissActiveDialog_44A400()
	}
	SetClientJoinState_43AF90(LobbyJoinBrowsing)
	SetLobbyJoinPending_69B558(0)
}

func Nox_client_guiXxx_43A9D0() {
	win := &wolWindowStorage
	win.mapPanel.Capture(false)
	DestroyWOLFilter()
	closeWOLNearby()
	if popup := win.serverInfo; popup != nil && popup.Parent() == nil {
		popup.StackPop()
		destroyClientWindow(popup)
		win.serverInfo = nil
	}
	if win.root != nil {
		destroyClientWindow(win.root)
	}
	*win = wolWindowState{}
	resetWOLWindowConnection()
	GetClient().Cli().GUI.Focus(nil)
	SetLobbyServerResultCount_69B584(0)
	clearWOLServers(false)
	StopLobbyDiscovery_554D10()
	GetClient().Nox_client_setCursorType(gui.Cursor(0))
	GetServer().SetUpdateFunc2(nil)
}
