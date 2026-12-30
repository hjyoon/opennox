package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	gameConnectionTypeListID   = 10352
	gameConnectionTypeAcceptID = 10353
)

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
	setServerOptionsHidden_459D80(true)
	// GAME.EXE 005AF440 uses the same four general.c keys as Server General.
	for _, key := range serverConnectionLabelKeys_5B15E4 {
		label := loadLocalizedString(key, serverGeneralStrings)
		serverOptionText(list, gui.EventListAddText, unsafe.Pointer(label), ^uintptr(0))
	}
	serverOptionEvent(list, gui.EventListSetSelection, 0, 0)
}

// sizeGameConnectionType_49C910 fits the connection labels and list caption.
// GAME.EXE PE32 file offset 0x09C910.
func sizeGameConnectionType_49C910(win, list, button *gui.Window) {
	render := GetClient().R2()
	font := render.GetFonts().AsFont(list.DrawData().FontC())
	height := (len(serverConnectionLabelKeys_5B15E4)+1)*(render.FontHeight(font)+1) + 2
	var widestLabel int
	for _, key := range serverConnectionLabelKeys_5B15E4 {
		label := loadLocalizedString(key, serverGeneralStrings)
		size, _ := measureWrappedTextNative_43F840(render, font, label, 0, noxrender.TextPlain)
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
	if event.EventCode() == gui.EventControlActivated {
		sender, _ := event.EventArgsC()
		control := AsWindowP(alloc.PointerFromNativeWord(sender))
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
		if id == gameConnectionTypeAcceptID {
			acceptGameConnectionType_49CA97()
		}
	}
	return gui.RawEventResp(1)
}

func acceptGameConnectionType_49CA97() {
	win := gameSetupWindows.connectionDialog_7131E8
	list := win.ChildByID(gameConnectionTypeListID)
	if list == nil {
		return
	}
	win.StackPop()
	win.Capture(false)
	if noxflags.HasGame(noxflags.GameModeChat) && Get_nox_server_sanctuaryHelp_54276() != 0 {
		showClientGameHelp()
	} else {
		setServerOptionsHidden_459D80(false)
	}
	reply := list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListGetSelection, 0, 0))
	selected := int32(gui.EventRespInt(reply))
	applyServerConnectionType(int(selected + 1))
	destroyClientWindow(win)
	gameSetupWindows.connectionDialog_7131E8 = nil
	GetClient().Cli().GUI.Focus(nil)
}

func applyServerConnectionType(connectionType int) {
	SetServerConnectionType_5D53A0(connectionType)
	setServerUpdateRate_40A6D0(defaultServerUpdateRate_40A710(int32(connectionType)))
}

func hasConnectionTypeDialog_49CB40() bool { return gameSetupWindows.connectionDialog_7131E8 != nil }
