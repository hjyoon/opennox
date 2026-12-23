package legacy

import (
	"image"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
)

func drawServerOptionsFrame(win *gui.Window, _ *gui.WindowData) int {
	cli := GetClient()
	mouse := cli.GetMousePos()
	pos, size := win.GlobalPos(), win.Size()
	cli.R2().DrawRectFilledAlpha(int(int32(pos.X)), int(int32(pos.Y)+25), int(int32(size.X)), int(int32(size.Y)-25))
	dismissServerOptionListOutside(serverOptionChild(serverWindows.options, serverOptionModeListID), mouse)
	return 1
}

func dismissServerOptionListOutside(list *gui.Window, mouse image.Point) {
	if list == nil || list.GetFlags().IsHidden() {
		return
	}
	pos, size := list.GlobalPos(), list.Size()
	x, y := int32(mouse.X), int32(mouse.Y)
	left, top := int32(pos.X), int32(pos.Y)
	if x < left || x > left+int32(size.X) || y < top || y > top+int32(size.Y) {
		list.Capture(false)
		list.SetHidden(true)
	}
}

func serverOptionWindowKey(event int, key, state uintptr) int {
	if event == (gui.WindowKeyPress{}).EventCode() {
		if key != uintptr(keybind.KeyEsc) {
			return 0
		}
		if state == 2 {
			Nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
			closeServerOptionsWindow_4597E0(false)
		}
	}
	return 1
}

func orderServerOptionTabs_459560(id int32) int {
	root := serverWindows.options
	if root == nil {
		return 0
	}
	selected := serverOptionChild(root, uint(id))
	if selected == nil || selected.Parent() == nil {
		return 0
	}
	parent := selected.Parent()
	var firstID, secondID int32
	switch id {
	case serverOptionAccessTabID:
		firstID, secondID = serverOptionGeneralTabID, serverOptionPlayersTabID
	case serverOptionPlayersTabID:
		firstID, secondID = serverOptionGeneralTabID, serverOptionAccessTabID
	case serverOptionGeneralTabID:
		firstID, secondID = serverOptionPlayersTabID, serverOptionAccessTabID
	default:
		return 0
	}
	first, second := serverOptionChild(root, uint(firstID)), serverOptionChild(root, uint(secondID))
	if first == nil || second == nil {
		return 0
	}
	first.SetParent(nil)
	first.SetParent(parent)
	second.SetParent(nil)
	second.SetParent(parent)
	selected.SetParent(nil)
	return selected.SetParent(parent)
}
