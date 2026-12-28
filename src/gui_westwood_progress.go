package opennox

import (
	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	westwoodProgressChecking   = 1801
	westwoodProgressConnecting = 1802
	westwoodProgressCancel     = 1806
)

func (st *westwoodOnlineScreen) showWestwoodLoginProgress_467F30(checkForUpdates bool) *gui.Window {
	// GAME.EXE 467F30 opens wolProg.wnd over the login screen's right panel.
	win := nox_new_window_from_file("wolProg.wnd", nil)
	if win == nil {
		return nil
	}
	update := win.ChildByID(westwoodProgressChecking)
	if update == nil || win.ChildByID(westwoodProgressConnecting) == nil || win.ChildByID(westwoodProgressCancel) == nil ||
		win.ShowModal() != 0 || win.StackPush() != 0 {
		win.Destroy()
		return nil
	}
	if checkForUpdates {
		showWestwoodProgressStage(update)
	} else {
		update.Hide()
	}
	win.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		switch ev := ev.(type) {
		case gui.WindowFocus:
			return gui.RawEventResp(1)
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
			return gui.RawEventResp(1)
		case *WindowControlActivated:
			if ev.Control.ID() == westwoodProgressCancel {
				st.cancelLogin()
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				return gui.RawEventResp(1)
			}
		}
		return nil
	})
	win.SetInputProc(st.handleWestwoodLoginProgressKey_467F70)
	win.Focus()
	return win
}

func (st *westwoodOnlineScreen) handleWestwoodLoginProgressKey_467F70(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if key, ok := event.(gui.WindowKeyPress); ok && key.Key == keybind.KeyEsc {
		if key.Pressed {
			clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
			st.cancelLogin()
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func showWestwoodProgressStage(win *gui.Window) {
	// GAME.EXE 00468080 and 004680B0 show and check the read-only indicators.
	win.Show()
	win.DrawData().SetStateFlags(4, true)
}
