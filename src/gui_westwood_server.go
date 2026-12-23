package opennox

import (
	"context"
	"errors"
	"slices"
	"strings"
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
	// GAME.EXE 449530 opens servlist.wnd during login and from the lobby.
	const (
		listID   = 1961
		okID     = 1962
		cancelID = 1963
	)
	dialog := newWestwoodModal("servlist.wnd", listID, okID, cancelID)
	if dialog == nil {
		return nil
	}
	centerWestwoodModal(dialog)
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
				i := gui.EventRespInt(view.list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0)))
				if i >= 0 && i < len(view.servers) {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					choose(view.servers[i])
				}
			case cancelID:
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				cancel()
			}
		}
		return nil
	})
	view.list.Focus()
	return view
}

func (view *westwoodServerList) fill(servers []xwis.LobbyServer, current string) {
	view.servers = servers[:min(len(servers), 16)] // Stock servlist.wnd holds 16 entries.
	view.list.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	for _, server := range view.servers {
		gui.AddScrollListBoxLine(view.list, server.Name)
	}
	i := slices.IndexFunc(view.servers, func(s xwis.LobbyServer) bool { return strings.EqualFold(s.Addr, current) })
	view.list.DispatchWindowMessage(gui.AsWindowEvent(0x4013, uintptr(max(0, i)), 0))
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
		view.fill(servers, st.client.Address())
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
