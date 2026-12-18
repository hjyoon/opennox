package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	disconnectDialog_7141C8    *gui.Window // GAME.EXE 004AB2D2 stores the discon.wnd root.
	disconnectIndicator_7141D0 *gui.Window // GAME.EXE 004AB29F stores the connection icon window.

	disconnectDialogKeysC_4AB340     unsafe.Pointer
	disconnectDialogMessagesC_4AB390 unsafe.Pointer
	disconnectIndicatorDrawC_4AB420  unsafe.Pointer
)

const (
	disconnectIconOffset_7141CC = 0x7141CC - 0x5D4594 // GAME.EXE 004AB26B stores the DisconnectIcon handle.
	disconnectWaitButtonID      = 576                 // discon.wnd Wait button, handled at 004AB407.
	disconnectExitButtonID      = 577                 // discon.wnd Exit button, handled at 004AB3B7.
)

// CreateDisconnectWindows_4AB260 initializes the icon and the modal dialog.
// GAME.EXE PE32 file offset 0xAB260.
func CreateDisconnectWindows_4AB260() int {
	icon := unsafe.Pointer(Nox_xxx_gLoadImg("DisconnectIcon").C())
	*memmap.PtrPtr(0x5D4594, disconnectIconOffset_7141CC) = icon
	displayWidth, displayHeight := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	windows := GetClient().Cli().GUI
	indicator := windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage, int(displayWidth-50), int(displayHeight/2+3), 50, 50, nil)
	indicator.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	disconnectIndicator_7141D0 = indicator
	windowFieldImage(indicator, *memmap.PtrPtr(0x5D4594, disconnectIconOffset_7141CC), 1)
	indicator.SetInputProc(nil)
	if disconnectIndicatorDrawC_4AB420 != nil {
		indicator.SetDrawC(disconnectIndicatorDrawC_4AB420)
	} else {
		indicator.SetDraw(drawDisconnectIndicator_4AB420)
	}
	indicator.SetTooltipFunc(nil)
	dialog := Nox_new_window_from_file("discon.wnd", disconnectDialogMessageProc_4AB390)
	disconnectDialog_7141C8 = dialog
	if disconnectDialogMessagesC_4AB390 != nil {
		dialog.SetMessageProcC(disconnectDialogMessagesC_4AB390)
		dialog.SetInputProcC(disconnectDialogKeysC_4AB340)
	} else {
		dialog.SetInputProc(disconnectDialogKeyProc_4AB340)
	}
	dialog.SetParent(nil)
	dialogEnd := dialog.EndPos
	dialogX := int32(int64(displayWidth)/2 - int64(dialogEnd.X)/2)
	dialogY := int32(int64(displayHeight)/2 - int64(dialogEnd.Y)/2)
	dialog.SetPos(image.Pt(int(dialogX), int(dialogY)))
	dialog.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	return 1
}

// drawDisconnectIndicator_4AB420 draws the icon at the window's image offset.
// GAME.EXE PE32 file offset 0xAB420.
func drawDisconnectIndicator_4AB420(indicator *gui.Window, _ *gui.WindowData) int {
	origin, drawData := indicator.GlobalPos(), indicator.DrawData()
	imageX := int32(int64(uint32(origin.X)) + int64(drawData.ImgPtVal.X))
	imageY := int32(int64(uint32(origin.Y)) + int64(drawData.ImgPtVal.Y))
	renderer := GetClient().R2()
	renderer.DrawImageAt(renderer.GetBag().AsImage(drawData.BgImageHnd), image.Pt(int(imageX), int(imageY)))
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

func disconnectDialogMessageProc_4AB390(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var sender *gui.Window
	if ev.EventCode() == gui.EventControlActivated {
		senderWord, _ := ev.EventArgsC()
		sender = (*gui.Window)(alloc.PointerFromNativeWord(senderWord))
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
		if internetGameFlag_85B7B0 != 0 && WOLState_41E2F0() == 9 {
			ClearWOLGameRecords_41F4B0()
			ClearWOLChannelEntries_41EC30()
			FreeMOTD_446490(0)
			MarkWOLConnectionLost_44B000()
		} else {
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
	if disconnectIndicator_7141D0 == nil {
		return -2
	}
	disconnectIndicator_7141D0.SetHidden(!show)
	return 0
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
