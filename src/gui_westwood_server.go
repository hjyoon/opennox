package opennox

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func (st *westwoodLobbyScreen) showServers() {
	// GAME.EXE 449530 loads servlist.wnd. Accepting a server reconnects the
	// signed-in account through the same lobby flow.
	const (
		listID   = 1961
		okID     = 1962
		cancelID = 1963
	)
	dialog := st.openDialog("servlist.wnd", listID, okID, cancelID)
	if dialog == nil {
		return
	}
	list, ok := dialog.ChildByID(listID), dialog.ChildByID(okID)
	westwoodScrollbar(dialog, list, 1965, 1966, 1964)
	ok.SetEnabled(false)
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
		servers = servers[:min(len(servers), 16)] // Stock servlist.wnd holds 16 entries.
		for _, server := range servers {
			gui.AddScrollListBoxLine(list, server.Name)
		}
		i := slices.IndexFunc(servers, func(s xwis.LobbyServer) bool { return strings.EqualFold(s.Addr, st.client.Address()) })
		list.Func94(gui.AsWindowEvent(0x4013, uintptr(max(0, i)), 0))
		ok.SetEnabled(true)
	})
	dialog.SetFunc94(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if sub44A4A0() {
			return nil
		}
		switch ev := ev.(type) {
		case *WindowEvent0x4005:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowEvent0x4007:
			switch ev.Win.ID() {
			case okID:
				i := gui.EventRespInt(list.Func94(gui.AsWindowEvent(0x4014, 0, 0)))
				if st.request == nil && i >= 0 && i < len(servers) {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					st.switchServer(servers[i].Addr)
				}
			case cancelID:
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				st.closeDialog()
			}
		}
		return nil
	})
	list.Focus()
}

func (st *westwoodLobbyScreen) switchServer(addr string) {
	old, profile := st.client, st.profile
	country, options := st.profiles.Country, st.profiles.Chat
	st.closeDialog()
	var replacement *xwis.Client
	var rooms []xwis.Room
	if st.run("Noxworld.c:ConChatServ", func(ctx context.Context) westwoodLobbyResult {
		_ = old.Close()
		cli, err := xwis.NewAccountClientWithAddress(ctx, addr, profile.Name, profile.Token)
		if err != nil {
			return westwoodLobbyResult{err: err}
		}
		if err = setWestwoodChatOptions(ctx, cli, country, options); err == nil {
			rooms, err = cli.ListRooms(ctx)
		}
		if err != nil {
			_ = cli.Close()
			return westwoodLobbyResult{err: err}
		}
		replacement = cli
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

func (st *westwoodLobbyScreen) replaceServer(cli *xwis.Client, rooms []xwis.Room) {
	st.client, st.chat = cli, cli.Chat()
	st.disconnected = false
	st.channel, st.recipient, st.users = "", "", nil
	st.revision, st.lastLine = ^uint64(0), 0
	st.rooms = chatRooms(rooms)
	for _, id := range []uint{1907, 1909} {
		st.root.ChildByID(id).Func94(gui.AsWindowEvent(0x400F, 0, 0))
	}
	st.showRooms()
	st.setChannelTitle()
	st.joinDefaultRoom()
}
