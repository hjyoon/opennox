package opennox

import (
	"context"
	"errors"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

type westwoodServerList struct {
	window, list, ok *gui.Window
	servers          []xwis.LobbyServer
}

type westwoodServerListResult struct {
	servers []xwis.LobbyServer
	err     error
}

func requestWestwoodServerList(load func(context.Context) ([]xwis.LobbyServer, error)) (context.CancelFunc, <-chan westwoodServerListResult) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	result := make(chan westwoodServerListResult, 1)
	go func() {
		servers, err := load(ctx)
		result <- westwoodServerListResult{servers: servers, err: err}
	}()
	return cancel, result
}

func newWestwoodServerList(cancel func(), choose func(xwis.LobbyServer)) *westwoodServerList {
	// GAME.EXE 00449530 opens servlist.wnd at its layout position in both flows.
	const (
		listID   = 1961
		okID     = 1962
		cancelID = 1963
	)
	dialog := newWestwoodModal("servlist.wnd", listID, okID, cancelID)
	if dialog == nil {
		return nil
	}
	view := &westwoodServerList{window: dialog, list: dialog.ChildByID(listID), ok: dialog.ChildByID(okID)}
	westwoodScrollbar(dialog, view.list, 1965, 1966, 1964)
	view.ok.SetEnabled(false)
	dialog.SetInputProc(westwoodDialogKey(cancel))
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if hasModalDialog_44A4A0() {
			return nil
		}
		switch ev := ev.(type) {
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowControlActivated:
			switch ev.Control.ID() {
			case okID:
				if server, ok := view.selected(); ok {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					choose(server)
				}
			case cancelID:
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				cancel()
			}
		case *WindowListSelection:
			if ev.List == view.list {
				// GAME.EXE 00449804 also disables OK on a deselection.
				_, ok := view.selected()
				view.ok.SetEnabled(ok)
			}
		}
		return nil
	})
	dialog.Focus()
	return view
}

func (view *westwoodServerList) selected() (xwis.LobbyServer, bool) {
	index := gui.EventRespInt(view.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListGetSelection, 0, 0)))
	if index < 0 || index >= len(view.servers) {
		return xwis.LobbyServer{}, false
	}
	return view.servers[index], true
}

func (view *westwoodServerList) fill(servers []xwis.LobbyServer) {
	view.servers = servers[:min(len(servers), 16)] // Stock servlist.wnd holds 16 entries.
	view.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	for _, server := range view.servers {
		gui.AddScrollListBoxLine(view.list, server.Name)
	}
	if len(view.servers) != 0 {
		// GAME.EXE 00449688 selects the first advertised chat server.
		view.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
	}
	view.ok.SetEnabled(len(view.servers) != 0)
}

func (st *westwoodLobbyScreen) showServers() {
	if st.dialog != nil || st.request != nil {
		return
	}
	view := newWestwoodServerList(st.closeDialog, st.switchServer)
	if view == nil {
		st.dialogMessage("Wol.c:Unknownerror")
		return
	}
	st.dialog = view.window
	var servers []xwis.LobbyServer
	st.run("", func(ctx context.Context) westwoodLobbyResult {
		var err error
		servers, err = xwis.ListLobbyServers(ctx)
		return westwoodLobbyResult{err: err}
	}, func(err error) {
		if err != nil || len(servers) == 0 {
			st.dialogMessage("Wol.c:Connectionerror")
			return
		}
		view.fill(servers)
	})
}

func (st *westwoodLobbyScreen) switchServer(selected xwis.LobbyServer) {
	old, profile := st.client, st.profile
	country, options := st.profiles.Country, st.profiles.Chat
	st.closeDialog()
	var replacement westwoodLoginResult
	var rooms []xwis.Room
	if st.run("Noxworld.c:ConChatServ", func(ctx context.Context) westwoodLobbyResult {
		_ = old.Close()
		login := authenticateWestwoodLogin(ctx, selected, profile, country, options)
		if login.err != nil {
			return westwoodLobbyResult{err: login.err}
		}
		cli := login.client
		var err error
		rooms, err = cli.ListRooms(ctx)
		if err != nil {
			_ = cli.Close()
			return westwoodLobbyResult{err: err}
		}
		replacement = login
		return westwoodLobbyResult{client: cli}
	}, func(err error) {
		if err == nil {
			st.replaceServer(replacement, rooms)
			return
		}
		id := strman.ID("Wol.c:Connectionerror")
		if errors.Is(err, xwis.ErrLoginRejected) {
			id = "Wol.c:InvalidPass"
		}
		st.slideOut(func() { returnFromWestwoodLobby(id) })
	}) {
		st.request.reconnect = true
	}
}

func (st *westwoodLobbyScreen) replaceServer(session westwoodLoginResult, rooms []xwis.Room) {
	legacy.CancelWOLLadderRequests()
	cli := session.client
	st.client, st.chat = cli, cli.Chat()
	st.ladderAddr = session.ladderAddr
	st.gameServices = session.gameServices
	st.disconnected = false
	st.channel, st.users, st.rosterResetRevision = "", nil, 0
	st.revision, st.lastLine = ^uint64(0), 0
	st.rooms = chatRooms(rooms)
	st.roomUsers = nil
	for _, id := range []uint{1907, westwoodLobbyUsers} {
		st.root.ChildByID(id).DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	}
	st.showRooms()
	st.setChannelTitle()
	st.addMessageOfTheDay()
	st.joinDefaultRoom()
}
