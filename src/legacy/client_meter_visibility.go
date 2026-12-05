package legacy

import "github.com/opennox/opennox/v1/client/gui"

var clientMeterRoot *gui.Window // PE32 006DE878. Health and mana meter root.

func SetClientMeterVisible_4721A0(visible int) { setClientMeterVisibility_4721A0(int32(visible) != 0) }

func setClientMeterVisibility_4721A0(visible bool) int32 {
	root := clientMeterRoot
	if root == nil {
		return -2
	}
	root.SetHidden(!visible)
	return 0
}
