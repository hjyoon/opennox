package legacy

import (
	"image"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
)

// drawServerOptionsFrame_458500 dims the lower pane and dismisses the mode list
// when the cursor is outside. GAME.EXE PE32 file offset 0x058500.
func drawServerOptionsFrame_458500(win *gui.Window, _ *gui.WindowData) int {
	cli := GetClient()
	pos, size := win.GlobalPos(), win.Size()
	cli.R2().DrawRectFilledAlpha(int(int32(pos.X)), int(int32(pos.Y)+25), int(int32(size.X)), int(int32(size.Y)-25))
	// GAME.EXE 0045855C reads the cursor coordinates after the dim operation.
	dismissServerOptionListOutside(serverOptionChild(serverWindows.options, serverOptionModeListID), cli.GetMousePos())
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

func serverOptionWindowInput(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	key, state := event.EventArgsC()
	return gui.RawEventResp(serverOptionWindowKey_458590(event.EventCode(), key, state))
}

// GAME.EXE 00458590 compares the key event, key and transition as DWORDs.
func serverOptionWindowKey_458590(event int, key, state uintptr) int {
	if int32(event) != gui.EventKeyPress {
		return 1
	}
	if uint32(key) != uint32(keybind.KeyEsc) {
		return 0
	}
	if uint32(state) == gui.KeyPressWord {
		Nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
		closeServerOptionsWindow_4597E0(false)
	}
	return 1
}

func showServerAutoAssignTooltip_457AA0(flags uint32) {
	showServerOptionTooltip(flags, "AutoAssignOnTT", "AutoAssignOffTT")
}

func showServerTeamDamageTooltip_457B00(flags uint32) {
	showServerOptionTooltip(flags, "TeamDamageOnTT", "TeamDamageOffTT")
}

func showServerOptionTooltip(flags uint32, on, off string) {
	key := off
	if flags&4 != 0 {
		key = on
	}
	SetCursorTooltipUTF16_4776B0(loadOriginalLocalizedString_40F1D0(key, serverOptionsStringsFile))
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
