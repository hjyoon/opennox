package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	disconnectDialog, disconnectIndicator             *gui.Window
	disconnectKeysC, disconnectProcC, disconnectDrawC unsafe.Pointer
)

func Sub_4AB260() int {
	icon := unsafe.Pointer(Nox_xxx_gLoadImg("DisconnectIcon").C())
	*memmap.PtrPtr(0x5D4594, 1309752) = icon
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	g := GetClient().Cli().GUI
	indicator := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage, int(width-50), int(height/2+3), 50, 50, nil)
	indicator.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	disconnectIndicator = indicator
	windowFieldImage(indicator, *memmap.PtrPtr(0x5D4594, 1309752), 1)
	indicator.SetInputProc(nil)
	if disconnectDrawC != nil {
		indicator.SetDrawC(disconnectDrawC)
	} else {
		indicator.SetDraw(drawDisconnectIndicator)
	}
	indicator.SetTooltipFunc(nil)
	win := Nox_new_window_from_file("discon.wnd", disconnectWindowProc)
	disconnectDialog = win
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

func drawDisconnectIndicator(win *gui.Window, _ *gui.WindowData) int {
	p, draw := win.GlobalPos(), win.DrawData()
	x := int(int32(int64(uint32(p.X)) + int64(draw.ImgPtVal.X)))
	y := int(int32(int64(uint32(p.Y)) + int64(draw.ImgPtVal.Y)))
	r := GetClient().R2()
	r.DrawImageAt(r.GetBag().AsImage(draw.BgImageHnd), image.Pt(x, y))
	return 1
}

func disconnectKeyEvent(win *gui.Window, event, key int32) int32 {
	if event != 21 {
		return 0
	}
	if key == 1 {
		return 1
	}
	if key == 57 {
		p := GetClient().GetMousePos()
		win.DispatchInputEvent(gui.AsWindowEvent(5, uintptr(uint32(p.X)|uint32(p.Y)<<16), 0))
	}
	return 0
}

func disconnectWindowKeys(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	a, _ := ev.EventArgsC()
	if disconnectKeyEvent(win, int32(ev.EventCode()), int32(a)) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func disconnectWindowProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var sender *gui.Window
	if ev.EventCode() == 16391 {
		word, _ := ev.EventArgsC()
		sender = (*gui.Window)(alloc.PointerFromNativeWord(word))
	}
	if handleDisconnectWindow(int32(ev.EventCode()), sender) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func handleDisconnectWindow(event int32, sender *gui.Window) int32 {
	if event == 23 {
		return 1
	}
	if event != 16391 {
		return 0
	}
	switch int32(sender.ID()) {
	case 576:
		FinishClientTimestampResync_43CF40()
	case 577:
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
	if disconnectIndicator == nil {
		return -2
	}
	disconnectIndicator.SetHidden(!show)
	return 0
}

func Sub_4AB4A0(show int) { setDisconnectIndicatorVisible(int32(show) != 0) }

func setDisconnectDialogVisible(show bool) int32 {
	win := disconnectDialog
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

func Sub_4AB4D0(show int) { setDisconnectDialogVisible(int32(show) != 0) }

func Sub_4AB470() {
	g := GetClient().Cli().GUI
	if g.OwnsWindow(disconnectDialog) {
		disconnectDialog.Destroy()
	}
	if g.OwnsWindow(disconnectIndicator) {
		disconnectIndicator.Destroy()
	}
	disconnectIndicator, disconnectDialog = nil, nil
}
