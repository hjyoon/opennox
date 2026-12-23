package opennox

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	westwoodFindTab     = 1931
	westwoodPageTab     = 1932
	westwoodFindName    = 1933
	westwoodFindResults = 1934
	westwoodPageMessage = 1935
	westwoodFindAction  = 1936
	westwoodFindDone    = 1937
	westwoodFindHelp    = 1938
	westwoodFindLabel   = 1939

	westwoodFindPageDelay = 10 * time.Second
)

type westwoodPeopleMode uint8

const (
	westwoodFindMode westwoodPeopleMode = iota
	westwoodPageMode
)

type westwoodFindPage struct {
	lobby         *westwoodLobbyScreen
	name, message *gui.Window
	list, action  *gui.Window
	help, label   *gui.Window
	mode          westwoodPeopleMode
	found         string
	requests      [2]westwoodPeopleRequest
	status        [2]string
}

type westwoodPeopleRequest struct {
	readyAt time.Time
	stop    context.CancelFunc
	result  <-chan westwoodPeopleResult
}

type westwoodPeopleResult struct {
	room string
	err  error
}

func (st *westwoodLobbyScreen) showFindPage() {
	// GAME.EXE 00448730 centers wolfind.wnd horizontally, retaining its layout Y.
	dialog := st.openDialog("wolfind.wnd", westwoodFindTab, westwoodPageTab, westwoodFindName, westwoodFindResults,
		westwoodPageMessage, westwoodFindAction, westwoodFindDone, westwoodFindHelp, westwoodFindLabel)
	if dialog == nil {
		return
	}
	pos := dialog.Offs()
	pos.X = (st.root.Size().X - dialog.Size().X) / 2
	dialog.SetPos(pos)

	findPage := &westwoodFindPage{
		lobby: st,
		name:  dialog.ChildByID(westwoodFindName), message: dialog.ChildByID(westwoodPageMessage),
		list: dialog.ChildByID(westwoodFindResults), action: dialog.ChildByID(westwoodFindAction),
		help: dialog.ChildByID(westwoodFindHelp), label: dialog.ChildByID(westwoodFindLabel),
	}
	st.findPage = findPage
	dialog.SetMessageProc(findPage.handleEvent_4489C0)
	findPage.showMode(westwoodFindMode)
	dialog.Focus()
}

func (f *westwoodFindPage) handleEvent_4489C0(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlActivated:
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		switch ev.Control.ID() {
		case westwoodFindTab:
			f.showMode(westwoodFindMode)
		case westwoodPageTab:
			f.showMode(westwoodPageMode)
		case westwoodFindAction:
			f.submit_448CF0()
		case westwoodFindDone:
			f.lobby.closeDialog()
		}
	case *WindowListSelection:
		if ev.List == f.list && ev.RowIndex == 0 && f.mode == westwoodFindMode && f.found != "" {
			if strings.EqualFold(f.found, f.lobby.channel) {
				f.setStatus(westwoodFindMode, "Woldlgs.c:AlreadyInChannel")
			} else {
				f.lobby.closeDialog()
				f.lobby.join(f.found)
			}
		}
	default:
		// GAME.EXE 00448F00 and 00448F60 submit from either entry field.
		if ev.EventCode() == gui.EventEntryCommit {
			f.submit_448CF0()
			return gui.RawEventResp(1)
		}
	}
	return nil
}

func (f *westwoodFindPage) showMode(mode westwoodPeopleMode) {
	f.mode = mode
	page := mode == westwoodPageMode
	f.list.SetHidden(page)
	f.message.SetHidden(!page)
	title, label, action := strman.ID("WolFind.wnd:Title"), strman.ID("WolFind.wnd:Loc"), strman.ID("WolFind.wnd:GoFind")
	if page {
		title, label, action = "WolFind.wnd:pageTitle", "WolFind.wnd:Msg", "WolFind.wnd:GoPage"
	}
	if f.status[mode] == "" {
		f.status[mode] = westwoodChatText(title)
	}
	f.drawStatus()
	f.label.DispatchWindowMessage(&gui.StaticTextSetText{Str: westwoodChatText(label), Val: -1})
	f.action.DrawData().SetText(westwoodChatText(action))
	f.action.SetEnabled(f.canSubmit(time.Now()))
}

func (f *westwoodFindPage) setStatus(mode westwoodPeopleMode, id strman.ID, args ...any) {
	f.status[mode] = westwoodChatText(id, args...)
	if mode == f.mode {
		f.drawStatus()
	}
}

func (f *westwoodFindPage) drawStatus() {
	f.help.DispatchWindowMessage(&gui.StaticTextSetText{Str: f.status[f.mode], Val: -1})
}

func (f *westwoodFindPage) canSubmit(now time.Time) bool {
	request := &f.requests[f.mode]
	return request.result == nil && now.After(request.readyAt)
}

func (f *westwoodFindPage) submit_448CF0() {
	now := time.Now()
	chat, mode := f.lobby.chat, f.mode
	if chat == nil || f.lobby.disconnected || !f.canSubmit(now) {
		return
	}
	page := mode == westwoodPageMode
	name := gui.EntryFieldValue(f.name)
	if !xwis.ValidLoginName(name) || page && name == "0" {
		f.setStatus(mode, "Woldlgs.c:InvalidUser")
		return
	}
	message := gui.EntryFieldValue(f.message)
	if page && message == "" {
		f.setStatus(mode, "Woldlgs.c:InvalidMessage")
		return
	}
	if page {
		f.setStatus(mode, "Woldlgs.c:Paging", name)
		gui.SetEntryFieldValue(f.message, "")
	} else {
		f.setStatus(mode, "Woldlgs.c:Searching", name)
	}

	readyAt := now.Add(westwoodFindPageDelay)
	ctx, cancel := context.WithDeadline(context.Background(), readyAt)
	result := make(chan westwoodPeopleResult, 1)
	f.requests[mode] = westwoodPeopleRequest{readyAt: readyAt, stop: cancel, result: result}
	f.action.SetEnabled(false)
	go func() {
		if page {
			result <- westwoodPeopleResult{err: chat.Page(ctx, name, message)}
		} else {
			room, err := chat.FindUser(ctx, name)
			result <- westwoodPeopleResult{room: room, err: err}
		}
	}()
}

func (f *westwoodFindPage) cancelRequests() {
	for _, request := range f.requests {
		if request.stop != nil {
			request.stop()
		}
	}
}

func (f *westwoodFindPage) poll(now time.Time) {
	for mode, request := range f.requests {
		select {
		case result := <-request.result:
			request.stop()
			f.requests[mode] = westwoodPeopleRequest{readyAt: request.readyAt}
			f.finish(westwoodPeopleMode(mode), result)
		default:
		}
	}
	// GAME.EXE 00448FC0 enables Go after ten seconds even when a reply arrived earlier.
	if enabled := f.canSubmit(now); f.action.GetFlags().IsEnabled() != enabled {
		f.action.SetEnabled(enabled)
	}
}

func (f *westwoodFindPage) finish(mode westwoodPeopleMode, result westwoodPeopleResult) {
	switch {
	case errors.Is(result.err, xwis.ErrChatUserUnavailable):
		f.setStatus(mode, "Woldlgs.c:UserNotOn")
	case errors.Is(result.err, context.DeadlineExceeded):
		// The original timer only re-enables Go.
	case result.err != nil:
		f.setStatus(mode, "Wolstate.c:UnknownResponse")
	case mode == westwoodPageMode:
		f.setStatus(mode, "Woldlgs.c:PageSuccess")
	default:
		f.showFindResult_4490C0(result.room)
	}
}

func (f *westwoodFindPage) showFindResult_4490C0(id string) {
	f.found = ""
	f.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	for _, room := range f.lobby.rooms {
		if strings.EqualFold(id, room.ID) {
			f.found = room.ID
			gui.AddScrollListBoxLineColor(f.list, westwoodRoomName(room), westwoodNoticeColor)
			f.setStatus(westwoodFindMode, "Woldlgs.c:FindSuccess")
			return
		}
	}
	if strings.HasPrefix(strings.ToLower(id), westwoodNoxChannelPrefix) {
		// GAME.EXE 004A3B43 inserts a blank row when the directory has no name.
		gui.AddScrollListBoxLineColor(f.list, " ", westwoodNoticeColor)
		f.setStatus(westwoodFindMode, "Woldlgs.c:FindSuccess")
		return
	}
	f.setStatus(westwoodFindMode, "Woldlgs.c:UserNotOn")
}
