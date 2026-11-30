package legacy

import "github.com/opennox/opennox/v1/client/gui"

func destroyClientWindow(win *gui.Window) int32 {
	if !GetClient().Cli().GUI.OwnsWindow(win) {
		return -2
	}
	win.Destroy()
	return 0
}
