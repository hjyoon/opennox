package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	gameConnectionTypeKeysOffset_5AF440 = 0x5AF440 - 0x587000 // PE32 table of four localization key pointers.
	gameConnectionTypes                 = 4
	gameConnectionTypeListID            = 10352
	gameConnectionTypeAcceptID          = 10353
	gameConnectionTypeSource            = `C:\NoxPost\src\client\Gui\conntype.c`
)

func gameConnectionTypeText(index int) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, gameConnectionTypeKeysOffset_5AF440+4*uintptr(index)))
	return loadLocalizedString(alloc.GoString(key), gameConnectionTypeSource)
}

// openGameConnectionType_49C820 opens the first-time host connection dialog.
// GAME.EXE PE32 file offset 0x09C820.
func openGameConnectionType_49C820() {
	if gameSetupWindows.connectionDialog_7131E8 != nil {
		return
	}
	win := Nox_new_window_from_file("conntype.wnd", gameConnectionTypeEvent_49CA60)
	if win == nil {
		return
	}
	list := win.ChildByID(gameConnectionTypeListID)
	button := win.ChildByID(gameConnectionTypeAcceptID)
	if list == nil || button == nil {
		destroyClientWindow(win)
		return
	}
	storeGUIWindowReference(&gameSetupWindows.connectionDialog_7131E8, win)
	showClientSetupDialog(win)
	sizeGameConnectionType_49C910(win, list, button)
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

// sizeGameConnectionType_49C910 fits the connection labels and list caption.
// GAME.EXE PE32 file offset 0x09C910.
func sizeGameConnectionType_49C910(win, list, button *gui.Window) {
	render := GetClient().R2()
	font := render.GetFonts().AsFont(list.DrawData().FontC())
	height := 5*(int(render.FontHeight(font))+1) + 2
	var widestLabel int
	for i := range gameConnectionTypes {
		size, _ := measureWrappedTextNative_43F840(render, font, gameConnectionTypeText(i), 0, noxrender.TextPlain)
		widestLabel = max(widestLabel, size.X)
	}
	captionSize, _ := measureWrappedTextNative_43F840(render, font, list.DrawData().TextUTF16(), 0, noxrender.TextPlain)
	list.SetSize(image.Pt(max(widestLabel+7, captionSize.X), height))
	win.SetSize(list.Size().Add(image.Pt(80, 80)))
	button.SetPos(list.End().Add(image.Pt(-button.Size().X, 10)))
}

// gameConnectionTypeEvent_49CA60 handles the first-host dialog controls.
// GAME.EXE PE32 file offset 0x09CA60.
func gameConnectionTypeEvent_49CA60(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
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
	win := gameSetupWindows.connectionDialog_7131E8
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
