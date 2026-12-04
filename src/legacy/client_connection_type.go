package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	gameConnectionTypes        = 4
	gameConnectionTypeListID   = 10352
	gameConnectionTypeAcceptID = 10353
	gameConnectionTypeSource   = `C:\NoxPost\src\client\Gui\conntype.c`
)

func gameConnectionTypeText(index int) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, 164928+4*uintptr(index)))
	return loadLocalizedString(alloc.GoString(key), gameConnectionTypeSource)
}

// openGameConnectionType implements the first-time host dialog at 0x49C820.
func openGameConnectionType() {
	if gameSetupWindows.connection != nil {
		return
	}
	win := Nox_new_window_from_file("conntype.wnd", gameConnectionTypeEvent)
	if win == nil {
		return
	}
	list := win.ChildByID(gameConnectionTypeListID)
	button := win.ChildByID(gameConnectionTypeAcceptID)
	if list == nil || button == nil {
		destroyClientWindow(win)
		return
	}
	storeGUIWindowReference(&gameSetupWindows.connection, win)
	showClientSetupDialog(win)
	sizeGameConnectionType(win, list, button)
	display := clientDisplayStorageNative
	size := win.Size()
	win.SetPos(image.Pt(int(display.width)/2-size.X/2, int(display.height)/2-size.Y/2))
	if ServerOptionsOpen_459DA0() == 0 {
		openServerOptionsWindow_457500()
	}
	setServerOptionsHidden(true)
	for i := range gameConnectionTypes {
		serverOptionText(list, 0x400d, unsafe.Pointer(gameConnectionTypeText(i)), ^uintptr(0))
	}
	serverOptionEvent(list, 0x4013, 0, 0)
}

func sizeGameConnectionType(win, list, button *gui.Window) {
	render := GetClient().R2()
	font := render.GetFonts().AsFont(list.DrawData().FontC())
	height := 5*(int(render.FontHeight(font))+1) + 2
	var width int
	for i := range gameConnectionTypes {
		text := alloc.GoString16(gameConnectionTypeText(i))
		width = max(width, render.GetStringSizeWrapped(font, text, 0).X)
	}
	titleWidth := render.GetStringSizeWrapped(font, list.DrawData().Text(), 0).X
	list.SetSize(image.Pt(max(width+7, titleWidth), height))
	win.SetSize(list.Size().Add(image.Pt(80, 80)))
	button.SetPos(list.End().Add(image.Pt(-button.Size().X, 10)))
}

func gameConnectionTypeEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 0x4007 {
		return gui.RawEventResp(1)
	}
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleGameConnectionTypeEvent(AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func handleGameConnectionTypeEvent(control *gui.Window) int {
	if control == nil {
		return 1
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	win := gameSetupWindows.connection
	if win == nil || control.ID() != gameConnectionTypeAcceptID {
		return 1
	}
	list := win.ChildByID(gameConnectionTypeListID)
	if list == nil {
		return 1
	}
	selected := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0)))
	if selected < 0 || selected >= gameConnectionTypes {
		return 1
	}
	applyServerConnectionType(selected + 1)
	win.StackPop()
	win.Capture(false)
	destroyClientWindow(win)
	GetClient().Cli().GUI.Focus(nil)
	if noxflags.HasGame(noxflags.GameModeChat) && Get_nox_server_sanctuaryHelp_54276() != 0 {
		showClientGameHelp()
	} else {
		setServerOptionsHidden(false)
	}
	return 1
}

func applyServerConnectionType(connectionType int) {
	SetServerConnectionType_5D53A0(connectionType)
	setServerUpdateRate_40A6D0(defaultServerUpdateRate_40A710(int32(connectionType)))
}
