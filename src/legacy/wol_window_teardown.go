package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// ResetLobbyJoinState_43A920 restores focus and dismisses the dialog before clearing the join state.
func ResetLobbyJoinState_43A920() {
	GetClient().Cli().GUI.Focus(wolWindowStorage.root)
	if MenuAnimationState_43BE30() == 0 || memmap.Uint32(0x5D4594, lobbyKeepDialogOnResetOffset_69B580) == 0 {
		DismissActiveDialog_44A400()
	}
	SetClientJoinState_43AF90(LobbyJoinBrowsing)
	SetLobbyJoinPending_69B558(0)
}

func CloseLobbyBrowser_43A9D0() {
	win := &wolWindowStorage
	win.mapPanel.Capture(false)
	DestroyWOLFilter_489FB0()
	closeNearbyWOLServers_4A2890()
	if popup := win.serverInfo; popup != nil && popup.Parent() == nil {
		popup.StackPop()
		destroyClientWindow(popup)
		win.serverInfo = nil
	}
	if win.root != nil {
		destroyClientWindow(win.root)
	}
	*win = wolWindowState{}
	ResetLobbyJoinState_43A920()
	GetClient().Cli().GUI.Focus(nil)
	SetLobbyServerResultCount_69B584(0)
	clearWOLServers(false)
	StopLobbyDiscovery_554D10()
	GetClient().Nox_client_setCursorType(gui.Cursor(0))
	GetServer().SetUpdateFunc2(nil)
}

// Deprecated: Use CloseLobbyBrowser_43A9D0.
func Nox_client_guiXxx_43A9D0() {
	CloseLobbyBrowser_43A9D0()
}
