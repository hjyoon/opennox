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
	legalSplashFramesRemaining_748284 int16       // GAME.EXE 004CC6F0 decrements this signed PE32 WORD each draw.
)

const (
	legalSplashInitialFrames_4CC5F6 = 300
	legalSplashInputReadyAt_4CC660  = 270
	legalSplashDismissButtonID      = 9901
	legalSplashClickPromptID        = 9910
)

// drawLegalSplashOverlay_4CC6F0 advances the splash countdown on each draw.
// GAME.EXE PE32 file offset 0x0CC6F0.
func drawLegalSplashOverlay_4CC6F0(_ *gui.Window, _ *gui.WindowData) int {
	legalSplashFramesRemaining_748284--
	if legalSplashFramesRemaining_748284 < 0 {
		legalSplashWindow_748260.Destroy()
		legalSplashWindow_748260 = nil
		showMainMenu_4A1C00()
	}
	if legalSplashFramesRemaining_748284 < legalSplashInputReadyAt_4CC660 {
		clickPrompt := legalSplashWindow_748260.ChildByID(legalSplashClickPromptID)
		clickPrompt.Show()
	}
	noxClient.r.Data().SetTextColor(noxcolor.RGB5551Color(150, 150, 150))
	noxClient.r.DrawString(nil, "TM", image.Pt(500, 150))
	return 1
}

// handleLegalSplashButton_4CC6A0 accepts the splash button after the input
// delay. GAME.EXE PE32 file offset 0x0CC6A0.
func handleLegalSplashButton_4CC6A0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if legalSplashFramesRemaining_748284 > legalSplashInputReadyAt_4CC660 {
		return gui.RawEventResp(1)
	}
	switch ev := ev.(type) {
	case *WindowControlActivated:
		if ev.Control.ID() == legalSplashDismissButtonID {
			win.Destroy()
			showMainMenu_4A1C00()
		}
		return gui.RawEventResp(1)
	default:
		return nil
	}
}

// handleLegalSplashKey_4CC660 admits the original press word two after the
// input delay. GAME.EXE PE32 file offset 0x0CC660.
func handleLegalSplashKey_4CC660(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if legalSplashFramesRemaining_748284 > legalSplashInputReadyAt_4CC660 {
		return gui.RawEventResp(1)
	}
	if ev == nil || uint32(ev.EventCode()) != gui.EventKeyPress {
		return nil
	}
	_, pressWord := ev.EventArgsC()
	if uint32(pressWord) == gui.KeyPressWord {
		win.Destroy()
		showMainMenu_4A1C00()
	}
	return gui.RawEventResp(1)
}

// showLegalSplash_4CC4E0 sets up the modal copyright window and its input
// countdown. GAME.EXE PE32 file offset 0x0CC4E0.
func showLegalSplash_4CC4E0() bool {
	win := newWindowFromFile(noxClient.GUI, "legal.wnd", handleLegalSplashButton_4CC6A0)
	legalSplashWindow_748260 = win
	if win == nil {
		return false
	}
	win.SetAllFuncs(handleLegalSplashKey_4CC660, nil, nil)
	win.ShowModal()
	legalNotice := win.ChildByID(9980)
	noticeText := legacy.WindowText_46AF00(legalNotice)
	noticeFont := noxClient.r.Fonts.AsFont(legacy.WindowFontPointer_46AF40(legalNotice))
	noticeHeight := noxClient.r.GetStringSizeWrapped(noticeFont, noticeText, 640).Y
	legalNotice.SetPos(image.Pt(0, 477-noticeHeight))
	var update string
	if !version.IsDev() && !version.IsLatest() {
		update = version.Latest()
	}
	setLegalSplashVersionLabels(win, update)
	win.ChildByID(9970).SetDraw(drawLegalSplashOverlay_4CC6F0)
	legalSplashFramesRemaining_748284 = legalSplashInitialFrames_4CC5F6
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
		dismissButton := win.ChildByID(legalSplashDismissButtonID)
		win.DispatchWindowMessage(&WindowControlActivated{Control: dismissButton})
	}
	legacy.QueueMusicTrack_43D9B0(14, 100)
	applyLegalSplashVersionColor(win)
	return true
}

func setLegalSplashVersionLabels(win *gui.Window, update string) {
	versionText := version.ClientVersion()
	versionLabel := win.ChildByID(9999)
	if update != "" {
		versionText += "\n\nRelease " + update + " is now available!"
		versionLabel.SetPos(versionLabel.Offs().Add(image.Pt(0, 10)))
	}
	versionLabel.DispatchWindowMessage(&gui.StaticTextSetText{Str: versionText})
	win.ChildByID(9998).DispatchWindowMessage(&gui.StaticTextSetText{Str: " "})
}

func applyLegalSplashVersionColor(win *gui.Window) {
	versionLabel := win.ChildByID(9999)
	draw := versionLabel.DrawData()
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
