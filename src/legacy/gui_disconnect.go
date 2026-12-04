package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	disconnectDialog_7141C8    *gui.Window // GAME.EXE 004AB2D2 stores the discon.wnd root.
	disconnectIndicator_7141D0 *gui.Window // GAME.EXE 004AB29F stores the connection icon window.

	disconnectKeysC, disconnectProcC, disconnectDrawC unsafe.Pointer
)

const (
	disconnectIconOffset_7141CC = 1309752 // GAME.EXE 004AB26B stores the DisconnectIcon handle.
	disconnectWaitButtonID      = 576     // discon.wnd Wait button, handled at 004AB407.
	disconnectExitButtonID      = 577     // discon.wnd Exit button, handled at 004AB3B7.
)

func CreateDisconnectWindows_4AB260() int {
	icon := unsafe.Pointer(Nox_xxx_gLoadImg("DisconnectIcon").C())
	*memmap.PtrPtr(0x5D4594, disconnectIconOffset_7141CC) = icon
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	g := GetClient().Cli().GUI
	indicator := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage, int(width-50), int(height/2+3), 50, 50, nil)
	indicator.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	disconnectIndicator_7141D0 = indicator
	windowFieldImage(indicator, *memmap.PtrPtr(0x5D4594, disconnectIconOffset_7141CC), 1)
	indicator.SetInputProc(nil)
	if disconnectDrawC != nil {
		indicator.SetDrawC(disconnectDrawC)
	} else {
		indicator.SetDraw(drawDisconnectIndicator_4AB420)
	}
	indicator.SetTooltipFunc(nil)
	win := Nox_new_window_from_file("discon.wnd", disconnectWindowProc)
	disconnectDialog_7141C8 = win
	if disconnectProcC != nil {
		win.SetMessageProcC(disconnectProcC)
		win.SetInputProcC(disconnectKeysC)
	} else {
		win.SetInputProc(disconnectWindowKeys)
	}
	win.SetParent(nil)
	end := win.EndPos
	win.SetPos(image.Pt(int(int32(int64(width)/2-int64(end.X)/2)), int(int32(int64(height)/2-int64(end.Y)/2))))
	win.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	return 1
}

func drawDisconnectIndicator_4AB420(win *gui.Window, _ *gui.WindowData) int {
	p, draw := win.GlobalPos(), win.DrawData()
	x := int(int32(int64(uint32(p.X)) + int64(draw.ImgPtVal.X)))
	y := int(int32(int64(uint32(p.Y)) + int64(draw.ImgPtVal.Y)))
	r := GetClient().R2()
	r.DrawImageAt(r.GetBag().AsImage(draw.BgImageHnd), image.Pt(x, y))
	return 1
}

func handleDisconnectKey_4AB340(win *gui.Window, event, keyCode int32) int32 {
	if event != 21 {
		return 0
	}
	if keyCode == 1 {
		return 1
	}
	if keyCode == 57 {
		mousePos := GetClient().GetMousePos()
		win.DispatchInputEvent(gui.AsWindowEvent(5, uintptr(uint32(mousePos.X)|uint32(mousePos.Y)<<16), 0))
	}
	return 0
}

func disconnectWindowKeys(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	keyWord, _ := ev.EventArgsC()
	if handleDisconnectKey_4AB340(win, int32(ev.EventCode()), int32(keyWord)) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func disconnectWindowProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var sender *gui.Window
	if ev.EventCode() == 16391 {
		senderWord, _ := ev.EventArgsC()
		sender = (*gui.Window)(alloc.PointerFromNativeWord(senderWord))
	}
	if handleDisconnectDialog_4AB390(int32(ev.EventCode()), sender) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func handleDisconnectDialog_4AB390(event int32, sender *gui.Window) int32 {
	if event == 23 {
		return 1
	}
	if event != 16391 {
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
			notifyWOLTimeout()
		}
		setDisconnectDialogVisible(false)
	}
	return 0
}

func MarkWOLConnectionLost_44B000() {
	legacyWords.wolLostConnectionNotice_69F0D4 = 1
}

func setDisconnectIndicatorVisible(show bool) int32 {
	if disconnectIndicator_7141D0 == nil {
		return -2
	}
	disconnectIndicator_7141D0.SetHidden(!show)
	return 0
}

func ShowDisconnectIndicator_4AB4A0(show int) { setDisconnectIndicatorVisible(int32(show) != 0) }

func setDisconnectDialogVisible(show bool) int32 {
	win := disconnectDialog_7141C8
	if show {
		GetClient().Nox_video_stopAllFades44E040()
		win.Show()
		win.ShowModal()
		win.StackPush()
		GetClient().Cli().GUI.Focus(win)
	} else {
		win.Hide()
		win.StackPop()
		GetClient().Cli().GUI.Focus(nil)
	}
	return int32(win.SetEnabled(show))
}

func ShowDisconnectDialog_4AB4D0(show int) { setDisconnectDialogVisible(int32(show) != 0) }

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
