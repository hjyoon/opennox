package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var chatStatusIcon, observerStatusIcon *gui.Window

func init() {
	gui.RegisterWindowDrawC(chatStatusDrawID, drawChatStatusIcon)
	gui.RegisterWindowDrawC(observerStatusDrawID, drawObserverStatusIcon)
}

func clientStatusIcon(slot **gui.Window, name string, imageSlot uintptr, aboveCenter int32, drawID unsafe.Pointer) *gui.Window {
	icon := Nox_xxx_gLoadImg(name).C()
	*memmap.PtrPtr(0x5D4594, imageSlot) = unsafe.Pointer(icon)
	display := clientDisplayStorageNative
	win := GetClient().Cli().GUI.NewWindowRaw(nil, 136, int(display.width-50), int(display.height/2-aboveCenter), 50, 50, nil)
	win.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	windowFieldImage(win, unsafe.Pointer(icon), 1)
	*slot = win
	if win != nil {
		win.AddCleanup(func() {
			if *slot == win {
				*slot = nil
			}
		})
		win.SetInputProcC(nil)
		win.SetDrawC(drawID)
		win.SetTooltipFunc(nil)
	}
	return win
}

func Nox_xxx_guiChatIconLoad_445650() int {
	win := clientStatusIcon(&chatStatusIcon, "ChatIcon", 825748, 50, chatStatusDrawID)
	if win == nil {
		return 0
	}
	const source = `C:\\NoxPost\\src\\client\\Gui\\chaticon.c`
	text := alloc.GoString16(loadLocalizedString("chatmode", source))
	win.DrawData().SetTooltip(GetClient().Cli().Strings(), text)
	return 1
}

func Nox_xxx_guiChatShowHide_445730(hidden bool) { setStatusHidden(chatStatusIcon, hidden) }

func Nox_xxx_cliToggleObsWindow_4357A0() { toggleObserverStatusIcon() }

func toggleObserverStatusIcon() int32 {
	player := LocalClientPlayer_853BB0()
	return setStatusHidden(observerStatusIcon, player == nil || player.StatusFlags&1 == 0)
}

func setStatusHidden(win *gui.Window, hidden bool) int32 {
	if win == nil {
		return -2
	}
	win.SetHidden(hidden)
	return 0
}

func Sub_445770() { destroyChatStatusIcon() }

func destroyChatStatusIcon() int32 {
	win := chatStatusIcon
	if !GetClient().Cli().GUI.OwnsWindow(win) {
		chatStatusIcon = nil
		return -2
	}
	win.Destroy()
	chatStatusIcon = nil
	return 0
}

func Sub_48C980() int {
	return bool2int(clientStatusIcon(&observerStatusIcon, "ObserverIcon", 1193716, 100, observerStatusDrawID) != nil)
}

func drawStatusImage(win *gui.Window) {
	data := win.DrawData()
	pos := win.GlobalPos().Add(data.ImagePoint())
	render := GetClient().R2()
	icon := render.GetBag().AsImage(data.BgImageHnd)
	render.DrawImageAt(icon, image.Pt(int(int32(pos.X)), int(int32(pos.Y))))
}

func drawChatStatusIcon(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 0
	}
	drawStatusImage(win)
	return 1
}

func drawObserverStatusIcon(win *gui.Window, _ *gui.WindowData) int {
	if win != nil && LocalClientPlayer_853BB0() != nil {
		const source = `C:\\NoxPost\\src\\client\\Gui\\guiobs.c`
		text := alloc.GoString16(loadLocalizedString("observermode", source))
		if observerStatusIcon != nil {
			observerStatusIcon.DrawData().SetTooltip(GetClient().Cli().Strings(), text)
		}
		drawStatusImage(win)
	}
	return 1
}
