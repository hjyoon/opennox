package legacy

import "github.com/opennox/opennox/v1/client/gui"

var shellBackdrop *gui.Window

var newShellBackdrop = func() *gui.Window {
	w, h := int(clientDisplayStorageNative.width), int(clientDisplayStorageNative.height)
	return GetClient().Cli().GUI.NewWindowRaw(nil, 552, 0, 0, w, h, nil)
}

var destroyShellBackdrop = func(win *gui.Window) {
	destroyClientWindow(win)
}

func Nox_xxx_gui_43E1A0(show int) { showShellBackdrop(int32(show) != 0) }

func showShellBackdrop(show bool) *gui.Window {
	if show {
		win := newShellBackdrop()
		storeGUIWindowReference(&shellBackdrop, win)
		if win != nil {
			win.DrawData().BgColorVal = clientRenderColors.black
		}
		return win
	}
	if win := shellBackdrop; win != nil {
		destroyShellBackdrop(win)
		shellBackdrop = nil
	}
	return nil
}
