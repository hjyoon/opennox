package legacy

import "github.com/opennox/opennox/v1/client/gui"

var clientMeterRoot *gui.Window

func Sub_4721A0(visible int) { setClientMeterVisibility(int32(visible) != 0) }

func setClientMeterVisibility(visible bool) int32 {
	root := clientMeterRoot
	if root == nil {
		return -2
	}
	root.SetHidden(!visible)
	return 0
}
