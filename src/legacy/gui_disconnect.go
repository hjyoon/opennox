package legacy

import (
	"image"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
)

var (
	disconnectDialog_7141C8    *gui.Window // GAME.EXE 004AB2D2 stores the discon.wnd root.
	disconnectIndicator_7141D0 *gui.Window // GAME.EXE 004AB29F stores the connection icon window.
)

const (
	disconnectWaitButtonID = 576 // discon.wnd Wait button, handled at 004AB407.
	disconnectExitButtonID = 577 // discon.wnd Exit button, handled at 004AB3B7.
)

// CreateDisconnectWindows_4AB260 initializes the icon and the modal dialog.
// GAME.EXE PE32 file offset 0xAB260.
func CreateDisconnectWindows_4AB260() int {
	// GAME.EXE 004AB26B stores the image handle at 007141CC.
	clientStatusIcon(&disconnectIndicator_7141D0, "DisconnectIcon", 3, drawDisconnectIndicator_4AB420)
	dialog := Nox_new_window_from_file("discon.wnd", disconnectDialogMessageProc_4AB390)
	storeGUIWindowReference(&disconnectDialog_7141C8, dialog)
	dialog.SetInputProc(disconnectDialogKeyProc_4AB340)
	dialog.SetParent(nil)
	// 004AB2F5 uses the dialog's end coordinates, including its authored offset.
	display := clientDisplayStorageNative
	dialogX := display.width/2 - int32(dialog.EndPos.X)/2
	dialogY := display.height/2 - int32(dialog.EndPos.Y)/2
	dialog.SetPos(image.Pt(int(dialogX), int(dialogY)))
	dialog.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	return 1
}

// drawDisconnectIndicator_4AB420 draws the icon at the window's image offset.
// GAME.EXE PE32 file offset 0xAB420.
func drawDisconnectIndicator_4AB420(indicator *gui.Window, _ *gui.WindowData) int {
	drawStatusImage(indicator, statusIconImagePosition(indicator))
	return 1
}

// handleDisconnectDialogKey_4AB340 consumes Escape and dispatches a mouse
// press at the cursor on Space. GAME.EXE PE32 file offset 0xAB340.
func handleDisconnectDialogKey_4AB340(dialog *gui.Window, eventCode, keyCode int32) int32 {
	if eventCode != gui.EventKeyPress {
		return 0
	}
	switch keyCode {
	case int32(keybind.KeyEsc):
		return 1
	case int32(keybind.KeySpace):
		mousePos := GetClient().GetMousePos()
		packedMousePos := uint32(mousePos.X) | uint32(mousePos.Y)<<16
		dialog.DispatchInputEvent(gui.AsWindowEvent(int(input.NOX_MOUSE_LEFT_DOWN), uintptr(packedMousePos), 0))
	}
	return 0
}

func disconnectDialogKeyProc_4AB340(dialog *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	keyWord, _ := ev.EventArgsC()
	if handleDisconnectDialogKey_4AB340(dialog, int32(ev.EventCode()), int32(keyWord)) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func disconnectDialogMessageProc_4AB390(dialog *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var sender *gui.Window
	if ev.EventCode() == gui.EventControlActivated {
		senderWord, _ := ev.EventArgsC()
		sender = dialog.GUI().ResolveLegacyWindow(senderWord)
	}
	if handleDisconnectDialog_4AB390(int32(ev.EventCode()), sender) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

// handleDisconnectDialog_4AB390 handles focus and the Wait and Exit buttons.
// GAME.EXE PE32 file offset 0xAB390.
func handleDisconnectDialog_4AB390(eventCode int32, sender *gui.Window) int32 {
	if eventCode == gui.EventWindowFocus {
		return 1
	}
	if eventCode != gui.EventControlActivated {
		return 0
	}
	switch int32(sender.ID()) {
	case disconnectWaitButtonID:
		FinishClientTimestampResync_43CF40()
	case disconnectExitButtonID:
		FinishShutdown_446380()
		if !FinishWOLLobbyShutdown_44632D() {
			notifyWOLTimeout_43B750()
		}
		setDisconnectDialogVisible_4AB4D0(false)
	}
	return 0
}

func MarkWOLConnectionLost_44B000() {
	legacyWords.wolLostConnectionNotice_69F0D4 = 1
}

func WOLConnectionLostNotice_69F0D4() bool { return legacyWords.wolLostConnectionNotice_69F0D4 == 1 }

// GAME.EXE PE32 file offset 0xAB4A0.
func setDisconnectIndicatorVisible_4AB4A0(show bool) int32 {
	return setStatusHidden(disconnectIndicator_7141D0, !show)
}

func ShowDisconnectIndicator_4AB4A0(show int) { setDisconnectIndicatorVisible_4AB4A0(int32(show) != 0) }

// setDisconnectDialogVisible_4AB4D0 changes visibility, focus and the modal
// stack. GAME.EXE PE32 file offset 0xAB4D0.
func setDisconnectDialogVisible_4AB4D0(show bool) int32 {
	dialog := disconnectDialog_7141C8
	if show {
		GetClient().Nox_video_stopAllFades44E040()
		dialog.Show()
		dialog.ShowModal()
		dialog.StackPush()
		GetClient().Cli().GUI.Focus(dialog)
	} else {
		dialog.Hide()
		dialog.StackPop()
		GetClient().Cli().GUI.Focus(nil)
	}
	return int32(dialog.SetEnabled(show))
}

func ShowDisconnectDialog_4AB4D0(show int) { setDisconnectDialogVisible_4AB4D0(int32(show) != 0) }

// DestroyDisconnectWindows_4AB470 releases the cached disconnect windows.
// GAME.EXE PE32 file offset 0xAB470.
func DestroyDisconnectWindows_4AB470() {
	g := GetClient().Cli().GUI
	if g.OwnsWindow(disconnectDialog_7141C8) {
		disconnectDialog_7141C8.Destroy()
	}
	if g.OwnsWindow(disconnectIndicator_7141D0) {
		disconnectIndicator_7141D0.Destroy()
	}
	disconnectIndicator_7141D0, disconnectDialog_7141C8 = nil, nil
}
