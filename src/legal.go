package opennox

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
)

var (
	legalSplashWindow_748260          *gui.Window // GAME.EXE 004CC4FD stores the loaded legal.wnd.
	legalSplashFramesRemaining_748284 int         // GAME.EXE 004CC6F0 decrements this PE32 WORD each draw.
)

func drawLegalSplashOverlay_4CC6F0(win *gui.Window, draw *gui.WindowData) int {
	legalSplashFramesRemaining_748284--
	if legalSplashFramesRemaining_748284 < 0 {
		legalSplashWindow_748260.Destroy()
		legalSplashWindow_748260 = nil
		showMainMenu_4A1C00()
	}
	if legalSplashFramesRemaining_748284 < 270 {
		clickPrompt := legalSplashWindow_748260.ChildByID(9910)
		clickPrompt.Show()
	}
	noxClient.r.Data().SetTextColor(noxcolor.RGB5551Color(150, 150, 150))
	noxClient.r.DrawString(nil, "TM", image.Pt(500, 150))
	return 1
}

func handleLegalSplashButton_4CC6A0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if legalSplashFramesRemaining_748284 > 270 {
		return gui.RawEventResp(1)
	}
	switch ev := ev.(type) {
	case *WindowControlActivated:
		if ev.Control.ID() == 9901 {
			win.Destroy()
			showMainMenu_4A1C00()
		}
		return gui.RawEventResp(1)
	default:
		return nil
	}
}

func handleLegalSplashKey_4CC660(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if legalSplashFramesRemaining_748284 <= 270 {
		ekey, ok := ev.(gui.WindowKeyPress)
		if !ok {
			return nil
		}
		if ekey.Pressed {
			win.Destroy()
			showMainMenu_4A1C00()
		}
	}
	return gui.RawEventResp(1)
}

func nox_game_showLegal_4CC4E0() {
	win := newWindowFromFile(noxClient.GUI, "legal.wnd", handleLegalSplashButton_4CC6A0)
	legalSplashWindow_748260 = win
	win.SetAllFuncs(handleLegalSplashKey_4CC660, nil, nil)
	win.ShowModal()
	legalNotice := win.ChildByID(9980)
	noticeText := legacy.WindowText_46AF00(legalNotice)
	noticeFont := noxClient.r.Fonts.AsFont(legacy.WindowFontPointer_46AF40(legalNotice))
	noticeHeight := noxClient.r.GetStringSizeWrapped(noticeFont, noticeText, 640).Y
	legalNotice.SetPos(image.Pt(0, 477-noticeHeight))
	vers := version.ClientVersion()
	versText := win.ChildByID(9999)
	if !version.IsDev() && !version.IsLatest() {
		vers += "\n\nRelease " + version.Latest() + " is now available!"
		versText.SetPos(versText.Offs().Add(image.Pt(0, 10)))
	}
	versText.DispatchWindowMessage(&gui.StaticTextSetText{Str: vers})
	win.ChildByID(9998).DispatchWindowMessage(&gui.StaticTextSetText{Str: " "})
	win.ChildByID(9970).SetDraw(drawLegalSplashOverlay_4CC6F0)
	legalSplashFramesRemaining_748284 = 300
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
		dismissButton := win.ChildByID(9901)
		win.DispatchWindowMessage(&WindowControlActivated{Control: dismissButton})
	}
	legacy.QueueMusicTrack_43D9B0(14, 100)
	nox_client_onShowLegal(win)
}

func nox_client_onShowLegal(win *gui.Window) {
	vers := win.ChildByID(9999)
	draw := vers.DrawData()
	// original version text color is grey, we change it to yellow
	// when the new release is available - highlight with green
	// and if it's a dev build - make the text red
	if version.IsDev() {
		draw.SetTextColor(noxcolor.RGB5551Color(255, 0, 0))
	} else if !version.IsLatest() {
		draw.SetTextColor(noxcolor.RGB5551Color(0, 242, 0))
	} else {
		draw.SetTextColor(noxcolor.RGB5551Color(242, 218, 0))
	}
}
