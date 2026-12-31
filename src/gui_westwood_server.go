package opennox

import (
	"context"
	"errors"
	"net"
	"syscall"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const westwoodServerConnectText = "Noxworld.c:ConChatServ"

type westwoodServerList struct {
	window, list, ok *gui.Window
	servers          []xwis.LobbyServer
}

type westwoodServerListResult struct {
	servers []xwis.LobbyServer
	err     error
}

func requestWestwoodServerList(load func(context.Context) ([]xwis.LobbyServer, error)) (context.CancelFunc, <-chan westwoodServerListResult) {
	// GAME.EXE 0041D564 passes 30 to RequestServerList.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	result := make(chan westwoodServerListResult, 1)
	go func() {
		servers, err := load(ctx)
		result <- westwoodServerListResult{servers: servers, err: err}
	}()
	return cancel, result
}

func newWestwoodServerList_449530(cancel func(), choose func(xwis.LobbyServer)) *westwoodServerList {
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
					choose(server)
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
				}
			case cancelID:
				cancel()
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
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
	view := newWestwoodServerList_449530(st.closeDialog, st.switchServer)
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
	if st.run(westwoodServerConnectText, func(ctx context.Context) westwoodLobbyResult {
		_ = old.Close()
		replacement = authenticateWestwoodLogin(ctx, selected, profile, country, options)
		return westwoodLobbyResult{client: replacement.client, err: replacement.err}
	}, func(err error) {
		if err == nil {
			st.replaceServer(replacement)
			return
		}
		// GAME.EXE 0041E1B0 handles the error modal before returning to Login.
		changeWOLState_41E300(westwoodPhaseError)
		st.closeWait()
		NewDialogWindow(nil, westwoodChatText("Wol.c:WolApierror"), westwoodChatText(westwoodLoginErrorID(err)),
			gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
		st.slideOut(func() { returnFromWestwoodLobby("") })
	}) {
		// GAME.EXE 0044990F enters the connecting phase on server confirmation.
		changeWOLState_41E300(westwoodPhaseChatConnect)
		st.request.reconnect = true
	}
}

func westwoodLoginErrorID(err error) strman.ID {
	// GAME.EXE 0041D1D0 selects the body from the WOL status. XWIS exposes
	// login rejections and the Go networking error from the relay instead.
	const winsockNetworkDown = syscall.Errno(10050)
	var netError net.Error
	var dnsError *net.DNSError
	switch {
	case errors.Is(err, xwis.ErrNicknameInUse):
		return "Wol.c:NickInUse"
	case errors.Is(err, xwis.ErrLoginRejected):
		return "Wol.c:InvalidPass"
	case errors.As(err, &netError) && netError.Timeout():
		return "Wol.c:TimeOut"
	case errors.As(err, &dnsError):
		return "Wol.c:ConnectionLookuperror"
	case errors.Is(err, syscall.ENETDOWN), errors.Is(err, winsockNetworkDown):
		return "Wol.c:ConnectionNetDown"
	default:
		return "Wol.c:Connectionerror"
	}
}

func (st *westwoodLobbyScreen) replaceServer(session westwoodLoginResult) {
	legacy.CancelWOLLadderRequests()
	cli := session.client
	st.client, st.chat = cli, cli.Chat()
	st.lastPageSequence = 0
	st.ladderAddr = session.ladderAddr
	st.gameServices = session.gameServices
	st.disconnected = false
	st.rooms, st.roomUsers = nil, nil
	changeWOLState_41E300(westwoodPhaseChat)
	// The success callback at GAME.EXE 0040CB33 slides out the old lobby
	// and runs 00447620 again, including the channel download.
	st.slideOut(func() {
		if !st.show() {
			returnFromWestwoodLobby("")
			return
		}
		if st.request != nil {
			st.showWait(st.request.wait)
		}
	})
}
