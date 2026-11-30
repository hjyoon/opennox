package opennox

import (
	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func (st *westwoodOnlineScreen) showLoginProgress() *gui.Window {
	// GAME.EXE 467F30 opens wolProg.wnd over the login screen's right panel.
	win := nox_new_window_from_file("wolProg.wnd", nil)
	if win == nil {
		return nil
	}
	update, connecting, connected := win.ChildByID(1801), win.ChildByID(1802), win.ChildByID(1803)
	if update == nil || connecting == nil || connected == nil || win.ChildByID(1806) == nil ||
		win.ShowModal() != 0 || win.StackPush() != 0 {
		win.Destroy()
		return nil
	}
	showWestwoodProgressStage(update)
	showWestwoodProgressStage(connecting)
	win.SetFunc94(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		switch ev := ev.(type) {
		case gui.WindowFocus:
			return gui.RawEventResp(1)
		case *WindowEvent0x4005:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
			return gui.RawEventResp(1)
		case *WindowEvent0x4007:
			if ev.Win.ID() == 1806 {
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				st.cancelLogin()
				return gui.RawEventResp(1)
			}
		}
		return nil
	})
	win.SetFunc93(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev, ok := ev.(gui.WindowKeyPress); ok && ev.Key == keybind.KeyEsc {
			if ev.Pressed {
				st.cancelLogin()
			}
			return gui.RawEventResp(1)
		}
		return nil
	})
	win.Focus()
	return win
}

func showWestwoodProgressStage(win *gui.Window) {
	win.Show()
	win.Flags |= gui.StatusEnabled
	win.DrawData().Field0Set(4, true)
}
