package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	chatStatusIcon            *gui.Window // PE32 0069DF24. Cleared at 0044577E.
	observerStatusIcon_6F7C84 *gui.Window // PE32 006F7C84. Stored at 0048C9BE.
)

func clientStatusIcon(slot **gui.Window, name string, verticalOffset int32, draw gui.WindowDrawFunc) *gui.Window {
	icon := Nox_xxx_gLoadImg(name)
	display := clientDisplayStorageNative
	win := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage,
		int(display.width-50), int(display.height/2+verticalOffset), 50, 50, nil)
	win.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	storeGUIWindowReference(slot, win)
	win.DrawData().SetBackgroundImage(icon)
	win.SetAllFuncs(nil, draw, nil)
	return win
}

func Nox_xxx_guiChatIconLoad_445650() int {
	// GAME.EXE 0044565A stores the image handle at 0069DF28 before creating the window.
	win := clientStatusIcon(&chatStatusIcon, "ChatIcon", -50, drawChatStatusIcon)
	if win == nil {
		return 0
	}
	const source = `C:\\NoxPost\\src\\client\\Gui\\chaticon.c`
	text := alloc.GoString16(loadLocalizedString("chatmode", source))
	win.DrawData().SetTooltip(GetClient().Cli().Strings(), text)
	return 1
}

func Nox_xxx_guiChatShowHide_445730(hidden bool) { setStatusHidden(chatStatusIcon, hidden) }

func Nox_xxx_cliToggleObsWindow_4357A0() { updateObserverStatusIcon_4357A0() }

func updateObserverStatusIcon_4357A0() int32 {
	player := LocalClientPlayer_853BB0()
	return setStatusHidden(observerStatusIcon_6F7C84, player == nil || player.StatusFlags&1 == 0)
}

func setStatusHidden(win *gui.Window, hidden bool) int32 {
	if win == nil {
		return -2
	}
	win.SetHidden(hidden)
	return 0
}

func DestroyChatStatusIcon_445770() { destroyChatStatusIcon_445770() }

func destroyChatStatusIcon_445770() int32 {
	win := chatStatusIcon
	if !GetClient().Cli().GUI.OwnsWindow(win) {
		chatStatusIcon = nil
		return -2
	}
	win.Destroy()
	chatStatusIcon = nil
	return 0
}

func LoadObserverStatusIcon_48C980() int {
	// GAME.EXE 0048C98A stores the image handle at 006F7C88.
	win := clientStatusIcon(&observerStatusIcon_6F7C84, "ObserverIcon", -100, drawObserverStatusIcon_48C9F0)
	return bool2int(win != nil)
}

func observerStatusIconIsVisible_48CA90() bool {
	win := observerStatusIcon_6F7C84
	return win != nil && !win.GetFlags().IsHidden()
}

func destroyObserverStatusIcon_48CAB0() int32 {
	if observerStatusIcon_6F7C84 == nil {
		return -2
	}
	result := destroyClientWindow(observerStatusIcon_6F7C84)
	observerStatusIcon_6F7C84 = nil
	return result
}

func statusIconImagePosition(win *gui.Window) image.Point {
	pos := win.GlobalPos().Add(win.DrawData().ImagePoint())
	return image.Pt(int(int32(pos.X)), int(int32(pos.Y)))
}

func drawStatusImage(win *gui.Window, pos image.Point) {
	imageHandle := win.DrawData().BgImageHnd
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(imageHandle), pos)
}

func drawChatStatusIcon(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 0
	}
	drawStatusImage(win, statusIconImagePosition(win))
	return 1
}

func drawObserverStatusIcon_48C9F0(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 1
	}
	// 0048CA01 takes the position before the tooltip lookup. 0048CA57
	// reads the background handle after the tooltip has been installed.
	pos := statusIconImagePosition(win)
	if LocalClientPlayer_853BB0() != nil {
		const source = `C:\\NoxPost\\src\\client\\Gui\\guiobs.c`
		text := alloc.GoString16(loadLocalizedString("observermode", source))
		if observerStatusIcon_6F7C84 != nil {
			observerStatusIcon_6F7C84.DrawData().SetTooltip(GetClient().Cli().Strings(), text)
		}
		drawStatusImage(win, pos)
	}
	return 1
}
