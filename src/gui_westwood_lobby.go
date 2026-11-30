package opennox

import (
	"context"
	"image"

	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	westwoodLobbyState = gui.StateID(1900)
	westwoodLobbyGames = 1905
)

var winWestwoodLobby *westwoodLobbyScreen

type westwoodLobbyScreen struct {
	root    *gui.Window
	anim    *gui.Anim
	account westwoodProfile
	load    westwoodRoomLoader
	rooms   []xwis.Room
	cancel  context.CancelFunc
	refresh <-chan westwoodRoomResult
}

func init() {
	gui.RegisterState(westwoodLobbyState, "Westwood Online Lobby", func() bool {
		return winWestwoodLobby != nil && winWestwoodLobby.show()
	})
}

func openWestwoodLobby(account westwoodProfile, load westwoodRoomLoader, rooms []xwis.Room) bool {
	st := &westwoodLobbyScreen{account: account, load: load, rooms: rooms}
	if !st.show() {
		return false
	}
	winWestwoodLobby = st
	return true
}

func (st *westwoodLobbyScreen) show() bool {
	// GAME.EXE 447620 opens wolchat.wnd with the same vertical animation
	// as the login window. The lobby has its own Games and Back buttons.
	root := nox_new_window_from_file("wolchat.wnd", nil)
	if root == nil {
		return false
	}
	for _, id := range []uint{1903, westwoodLobbyGames, 1906, 1907, 1908, 1909, 1916} {
		if root.ChildByID(id) == nil {
			root.Destroy()
			return false
		}
	}
	if root.ShowModal() != 0 {
		root.Destroy()
		return false
	}
	st.root = root
	root.SetFunc94(st.proc)
	root.SetFunc93(sub4A18E0)
	root.AddCleanup(func() {
		if st.root == root {
			st.releaseWindow()
		}
	})
	westwoodScrollbar(root, root.ChildByID(1907), 1918, 1919, 1917)
	westwoodScrollbar(root, root.ChildByID(1908), 1921, 1922, 1920)
	westwoodScrollbar(root, root.ChildByID(1909), 1924, 1925, 1923)
	for _, id := range []uint{1902, 1904, 1910, 1913, 1914, 1926, 1927} {
		root.ChildByID(id).SetEnabled(false)
	}
	st.showRooms()
	st.anim = gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
	st.anim.StateID = westwoodLobbyState
	noxClient.GameAddStateCode(westwoodLobbyState)
	guiOptsBack.Hide()
	gui.FocusMainBg()
	return true
}

func (st *westwoodLobbyScreen) showRooms() {
	list := st.root.ChildByID(1908)
	list.Func94(gui.AsWindowEvent(0x400F, 0, 0))
	for _, room := range st.rooms {
		if room.Game == nil {
			gui.AddScrollListBoxLine(list, room.Name)
		}
	}
}

func (st *westwoodLobbyScreen) status(text string) {
	st.root.ChildByID(1916).Func94(&gui.StaticTextSetText{Str: text, Val: -1})
}

func (st *westwoodLobbyScreen) pollRefresh() {
	if st == nil || st.refresh == nil {
		return
	}
	select {
	case result := <-st.refresh:
		st.stopRefresh()
		if result.err != nil {
			st.status(strMan.GetStringInFile("Wol.c:Connectionerror", "wolchat.c"))
			return
		}
		st.rooms = result.rooms
		st.showRooms()
		st.status("")
	default:
	}
}

func (st *westwoodLobbyScreen) stopRefresh() {
	if st.cancel != nil {
		st.cancel()
		st.cancel, st.refresh = nil, nil
	}
}

func (st *westwoodLobbyScreen) proc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st.anim.State() != gui.AnimInDone {
		return nil
	}
	switch ev := ev.(type) {
	case *WindowEvent0x4005:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
	case *WindowEvent0x4007:
		switch ev.Win.ID() {
		case 1903:
			if st.refresh == nil {
				st.status(strMan.GetStringInFile("Wolchat.c:LoadingChannels", "wolchat.c"))
				st.cancel, st.refresh = requestWestwoodRooms(st.load, st.account)
			}
		case westwoodLobbyGames:
			st.slideOut(openWestwoodOnlineServers)
		case 1906:
			backFromWestwoodLobby()
		default:
			return nil
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
	default:
		return nil
	}
	return gui.RawEventResp(1)
}

func (st *westwoodLobbyScreen) releaseWindow() {
	st.stopRefresh()
	st.anim.Free()
	st.anim = nil
	st.root = nil
	guiOptsBack.Show()
}

func closeWestwoodLobby() {
	st := winWestwoodLobby
	winWestwoodLobby = nil
	if st != nil && st.root != nil {
		root := st.root
		st.releaseWindow()
		root.Destroy()
	}
}

func (st *westwoodLobbyScreen) slideOut(next func()) {
	if st == nil || st.anim.State() != gui.AnimInDone {
		return
	}
	st.anim.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.anim.SetDoneOut(func() {
		root := st.root
		st.releaseWindow()
		root.Destroy()
		next()
	})
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
}

func backFromWestwoodLobby() {
	winWestwoodLobby.slideOut(func() {
		closeWestwoodLobby()
		noxClient.GamePopState()
		if !noxClient.GameStateSwitch() {
			noxClient.GamePopStateUntil(client.StateMainMenu)
			nox_game_showMainMenu_4A1C00()
		}
	})
}
