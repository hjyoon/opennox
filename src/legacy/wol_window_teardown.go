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
	SetClientJoinState_43AF90(0)
	Set_dword_5d4594_815044(0)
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
	Set_nox_wol_server_result_cnt_815088(0)
	clearWOLServers(false)
	Sub_554D10()
	GetClient().Nox_client_setCursorType(gui.Cursor(0))
	GetServer().SetUpdateFunc2(nil)
}
