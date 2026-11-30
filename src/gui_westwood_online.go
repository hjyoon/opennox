package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	westwoodOnlineState = gui.StateID(1700)
	westwoodOnlineLogin = 1706
)

var winWestwoodOnline *westwoodOnlineScreen

type westwoodOnlineScreen struct {
	root *gui.Window
	anim *gui.Anim
}

func init() {
	gui.RegisterState(westwoodOnlineState, "Westwood Online", showWestwoodOnline)
}

func showWestwoodOnline() bool {
	// GAME.EXE 44A560 opens the stock login window and slides it in from the left.
	root := nox_new_window_from_file("wolapi.wnd", nil)
	if root == nil {
		return false
	}
	login := root.ChildByID(westwoodOnlineLogin)
	if login == nil || root.ShowModal() != 0 {
		root.Destroy()
		return false
	}
	// OpenNox public discovery is account-free. Keep the stock layout while
	// disabling the Westwood account controls.
	for _, id := range []uint{1701, 1702, 1703, 1705} {
		root.ChildByID(id).SetEnabled(false)
	}
	login.DrawData().SetTooltip(strMan, "Open the online server list")
	st := &westwoodOnlineScreen{root: root}
	root.SetFunc94(st.proc)
	root.AddCleanup(st.release)
	st.anim = gui.NewAnim(root, image.Point{}, image.Pt(-480, 0), image.Pt(20, 0), image.Pt(-40, 0))
	st.anim.StateID = westwoodOnlineState
	winWestwoodOnline = st
	noxClient.GameAddStateCode(westwoodOnlineState)
	sub_4A1BE0(1)
	sub_4A1A40(0)
	guiSetBackButtonText("OptsBack.wnd:Back")
	gui.FocusMainBg()
	return true
}

func (st *westwoodOnlineScreen) proc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowEvent0x4005:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowEvent0x4007:
		if ev.Win.ID() == westwoodOnlineLogin && st.slideOut(openWestwoodOnlineServers) {
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return gui.RawEventResp(1)
		}
	}
	return nil
}

func (st *westwoodOnlineScreen) release() {
	st.anim.Free()
	st.anim = nil
	if winWestwoodOnline == st {
		winWestwoodOnline = nil
	}
}

func (st *westwoodOnlineScreen) slideOut(next func()) bool {
	if st == nil || st.anim.State() != gui.AnimInDone {
		return false
	}
	st.anim.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.anim.SetDoneOut(func() {
		st.release()
		st.root.Destroy()
		next()
	})
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
	return true
}

func backFromWestwoodOnline() {
	winWestwoodOnline.slideOut(func() {
		noxClient.GamePopState()
		if !noxClient.GameStateSwitch() {
			noxClient.GamePopStateUntil(client.StateMainMenu)
			nox_game_showMainMenu_4A1C00()
		}
	})
}

func openWestwoodOnlineServers() {
	connectionSetMode43AF50(0)
	noxServer.Announce = true
	if noxGameShowGameSelNative() == 0 && !noxClient.GameStateSwitch() {
		noxClient.GamePopStateUntil(client.StateMainMenu)
		nox_game_showMainMenu_4A1C00()
	}
}
