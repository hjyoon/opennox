package opennox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	westwoodLobbyState    = gui.StateID(1900)
	westwoodLobbyFind     = 1902
	westwoodLobbyOpts     = 1904
	westwoodLobbyGames    = 1905
	westwoodLobbyUsers    = 1909
	westwoodLobbyEntry    = 1910
	westwoodLobbyServer   = 1914
	westwoodLobbyClans    = 1926
	westwoodLobbyLadder   = 1927
	westwoodLobbyTabWidth = 150

	westwoodNoxChannelPrefix = "#lob_37_"
	westwoodLoadingChannels  = "Wolchat.c:LoadingChannels"
	westwoodUpdatingChannels = "Wolchat.c:UpdatingChannels"
)

// GAME.EXE 4471A0, 447250, 447310, 447380 and 4484D0 use these list box palette indices.
const (
	westwoodPageColor    = 4
	westwoodPublicColor  = 6
	westwoodPrivateColor = 7
	westwoodNoticeColor  = 9
	westwoodActionColor  = 13
	westwoodNameColor    = 14
)

var winWestwoodLobby *westwoodLobbyScreen

type westwoodLobbyScreen struct {
	root, dialog, locale, wait *gui.Window
	rosterMenu                 *gui.Window
	findPage                   *westwoodFindPage
	anim                       *gui.Anim
	client                     *xwis.Client
	ladderAddr                 string
	gameServices               xwis.WestwoodGameServices
	chat                       *xwis.Chat
	profile                    westwoodProfile
	profiles                   westwoodProfiles
	profilePath                string
	rooms                      []xwis.Room
	roomUsers                  map[string]int
	previousTabWidth           int

	channel, lastChannel string
	users                []westwoodRosterMember
	rosterResetRevision  uint64
	revision, lastLine   uint64
	lastPageSequence     uint64
	request              *westwoodLobbyRequest
	disconnected         bool
}

type westwoodLobbyRequest struct {
	cancel    context.CancelFunc
	result    <-chan westwoodLobbyResult
	wait      strman.ID
	dialog    *gui.Window
	finish    func(error)
	reconnect bool
}

type westwoodLobbyResult struct {
	client    *xwis.Client
	rooms     []xwis.Room
	refreshed bool
	err       error
}

func init() {
	legacy.ActiveWestwoodLadderServer = func() (string, uint32) {
		return westwoodLadderAddress(), xwis.NoxProductSKU
	}
	gui.RegisterState(westwoodLobbyState, "Westwood Online Lobby", func() bool {
		return winWestwoodLobby != nil && winWestwoodLobby.show()
	})
}

func openWestwoodLobby(profile westwoodProfile, profiles westwoodProfiles, profilePath string, session westwoodLoginResult) bool {
	cli := session.client
	st := &westwoodLobbyScreen{
		client: cli, ladderAddr: session.ladderAddr, gameServices: session.gameServices,
		profile: profile, profiles: profiles, profilePath: profilePath,
	}
	if cli != nil {
		st.chat = cli.Chat()
	}
	if !st.show() {
		return false
	}
	winWestwoodLobby = st
	return true
}

func westwoodLadderAddress() string {
	st := winWestwoodLobby
	if st == nil || st.client == nil || st.ladderAddr == "" || st.disconnected ||
		noxServer == nil || !noxServer.Announce || !noxflags.HasGame(noxflags.GameOnline) {
		return ""
	}
	select {
	case <-st.client.Done():
		return ""
	default:
		return st.ladderAddr
	}
}

func hasWestwoodPlayerLadder() bool {
	return legacy.InternetGameFlag_85B7B0() != 0 || westwoodLadderAddress() != ""
}

func chatRooms(rooms []xwis.Room) []xwis.Room {
	return slices.DeleteFunc(rooms, func(room xwis.Room) bool { return !room.IsChat() })
}

func (st *westwoodLobbyScreen) show() bool {
	// GAME.EXE 447620 opens wolchat.wnd with the same vertical animation
	// as the login window. The lobby has its own Games and Back buttons.
	if st.anim != nil {
		return true
	}
	changeWOLState_41E300(westwoodPhaseChat)
	root := nox_new_window_from_file("wolchat.wnd", nil)
	if root == nil {
		return false
	}
	for _, id := range []uint{1903, westwoodLobbyFind, westwoodLobbyOpts, westwoodLobbyGames, 1906, 1907, 1908, westwoodLobbyUsers, westwoodLobbyEntry, 1913, westwoodLobbyServer, 1916} {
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
	if render := root.GUI().Render(); render != nil {
		// GAME.EXE 447639 places the channel count at the 150-pixel tab stop.
		st.previousTabWidth = render.TabWidth()
		render.SetTabWidth(westwoodLobbyTabWidth)
	}
	root.SetMessageProc(st.handleWestwoodLobbyEvent_447CC0)
	root.SetInputProc(handleMenuEscape_4A18E0)
	root.SetDraw(st.drawWestwoodLobby_4483A0)
	root.AddCleanup(func() {
		if st.root == root {
			st.releaseWindow()
		}
	})
	westwoodScrollbar(root, root.ChildByID(1907), 1918, 1919, 1917)
	westwoodScrollbar(root, root.ChildByID(1908), 1921, 1922, 1920)
	westwoodScrollbar(root, root.ChildByID(westwoodLobbyUsers), 1924, 1925, 1923)
	gui.SetScrollListBoxTextMode(root.ChildByID(1907))
	for _, id := range []uint{1908, westwoodLobbyUsers} {
		root.ChildByID(id).SetInputProc(handleWestwoodLobbyListInput_447BF0)
	}
	root.ChildByID(westwoodLobbyFind).SetEnabled(st.chat != nil)
	root.ChildByID(westwoodLobbyOpts).SetEnabled(st.chat != nil)
	root.ChildByID(westwoodLobbyServer).SetEnabled(st.client != nil)
	st.channel, st.users, st.rosterResetRevision = "", nil, 0
	st.rebuildWestwoodChannelDirectory_446E60()
	st.revision = ^uint64(0)
	st.lastLine = 0
	st.setChannelTitle()
	st.addMessageOfTheDay()
	st.anim = createMenuSlideAnimation_43C5B0(root, 0, 0, 0, -480, 0, 20, 0, -40)
	st.anim.StateID = westwoodLobbyState
	noxClient.GameAddStateCode(westwoodLobbyState)
	st.focusWestwoodChatEntry_447600()
	st.loadRooms(true)
	return true
}

func (st *westwoodLobbyScreen) focusWestwoodChatEntry_447600() {
	if st.root != nil && !hasModalDialog_44A4A0() {
		st.root.ChildByID(westwoodLobbyEntry).Focus()
	}
}

func handleWestwoodLobbyListInput_447BF0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	code := ev.EventCode()
	if code != int(input.NOX_MOUSE_WHEEL_UP) && code != int(input.NOX_MOUSE_WHEEL_DOWN) {
		return gui.ScrollListBoxProc(win, ev)
	}
	// GAME.EXE 447BF0 sends the corresponding scrollbar arrow notification.
	d := (*gui.ScrollListBoxData)(win.WidgetData)
	if d != nil {
		button := d.ScrollUpButton
		if code == int(input.NOX_MOUSE_WHEEL_DOWN) {
			button = d.ScrollDownButton
		}
		if button != nil {
			win.DispatchWindowMessage(gui.AsWindowPointerEvent(0x4007, button, 0))
		}
	}
	return nil
}

func (st *westwoodLobbyScreen) rebuildWestwoodChannelDirectory_446E60() {
	list := st.root.ChildByID(1908)
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	for _, room := range st.rooms {
		gui.AddScrollListBoxLineColor(list, formatWestwoodChannelDirectoryRow_41F330(room, westwoodRoomCount(room, st.roomUsers)), westwoodNameColor)
	}
}

func westwoodRoomCount(room xwis.Room, counts map[string]int) int {
	if count, ok := counts[strings.ToLower(room.ID)]; ok {
		return count
	}
	return room.Users
}

func formatWestwoodChannelDirectoryRow_41F330(room xwis.Room, count int) string {
	return fmt.Sprintf("%s\t%d", westwoodRoomName(room), count)
}

func (st *westwoodLobbyScreen) updateRoomRows(counts map[string]int, channelChanged bool) {
	if !channelChanged && maps.Equal(st.roomUsers, counts) {
		return
	}
	list := st.root.ChildByID(1908)
	if channelChanged {
		// GAME.EXE 446CC0 clears the choice when leaving a channel.
		list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, ^uintptr(0), 0))
	}
	for i, room := range st.rooms {
		count := westwoodRoomCount(room, counts)
		changed := count != westwoodRoomCount(room, st.roomUsers)
		joined := strings.EqualFold(st.channel, room.ID)
		if changed {
			label := formatWestwoodChannelDirectoryRow_41F330(room, count)
			if joined {
				// GAME.EXE 41F230 replaces the joined row before selecting it again.
				list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListDeleteItem, uintptr(i), 0))
				list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetInsertIndex, uintptr(i), 0))
				gui.AddScrollListBoxLineColor(list, label, westwoodNameColor)
			} else {
				// Keep independent relay counts, including advertised empty channels, in place.
				list.DispatchWindowMessage(&WindowListSetItemText{RowIndex: i, Text: label})
			}
		}
		if joined && (changed || channelChanged) {
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(i), 0))
		}
	}
}

func (st *westwoodLobbyScreen) channelName() string {
	for _, room := range st.rooms {
		if strings.EqualFold(st.channel, room.ID) {
			return westwoodRoomName(room)
		}
	}
	return strings.TrimPrefix(st.channel, "#")
}

func westwoodRoomName(room xwis.Room) string {
	if num, ok := strings.CutPrefix(strings.ToLower(room.ID), westwoodNoxChannelPrefix); ok {
		if i, err := strconv.ParseUint(num, 10, 16); err == nil {
			id := strman.ID(fmt.Sprintf("WolChat.c:Nox_Lobby_%d", i+1))
			if name, found := strMan.GetVariant(id); found {
				return name.Str
			}
		}
	}
	return room.Name
}

func westwoodChatText(id strman.ID, args ...any) string {
	text := strMan.GetStringInFile(id, "wolchat.c")
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(strings.ReplaceAll(text, "%S", "%s"), args...)
}

func (st *westwoodLobbyScreen) setChannelTitle() {
	title := westwoodChatText("WolChat.c:NoChannel", st.profile.Name)
	if st.channel != "" {
		title = westwoodChatText("WolChat.c:messageTitle", st.profile.Name, st.channelName())
	}
	st.root.ChildByID(1916).DispatchWindowMessage(&gui.StaticTextSetText{Str: title, Val: -1})
	st.root.ChildByID(1913).SetEnabled(st.channel != "")
	st.root.ChildByID(1903).SetEnabled(st.client != nil)
}

func (st *westwoodLobbyScreen) addChatLine(text string, color int) {
	gui.AddScrollListBoxLineColor(st.root.ChildByID(1907), text, color)
}

func (st *westwoodLobbyScreen) addMessageOfTheDay() {
	if st.client == nil {
		return
	}
	// GAME.EXE 446D50 restores the server notice when the lobby opens.
	for _, line := range st.client.MessageOfTheDay() {
		if line == "" {
			line = " "
		}
		st.addChatLine(line, westwoodNoticeColor)
	}
}

func (st *westwoodLobbyScreen) formatMessage(line xwis.ChatMessage) (string, int) {
	own := strings.EqualFold(line.From, st.profile.Name)
	if st.profiles.Chat.Filter && !own {
		line.Text = filterWestwoodChat(line.Text)
	}
	switch {
	case line.Page:
		return westwoodChatText("WolChat.c:PageMsg", line.From, line.Text), westwoodPageColor
	case line.To != "" && own:
		if line.Action {
			return westwoodChatText("WolChat.c:PrivateToAction", line.To, line.From, line.Text), westwoodActionColor
		}
		return westwoodChatText("WolChat.c:PrivateTomessage", line.To, line.Text), westwoodPrivateColor
	case line.To != "":
		if line.Action {
			return westwoodChatText("WolChat.c:PrivateAction", line.From, line.Text), westwoodActionColor
		}
		return westwoodChatText("WolChat.c:Privatemessage", line.From, line.Text), westwoodPrivateColor
	case line.Action:
		return line.From + " " + line.Text, westwoodActionColor
	default:
		return "<" + line.From + "> " + line.Text, westwoodPublicColor
	}
}

func (st *westwoodLobbyScreen) updateChat() {
	if st.chat == nil {
		return
	}
	snap, changed := st.chat.Snapshot(st.revision)
	if changed {
		st.applyChatSnapshot(snap)
	}
}

func (st *westwoodLobbyScreen) applyChatSnapshot(snap xwis.ChatSnapshot) {
	st.revision = snap.Revision
	channelChanged := !strings.EqualFold(st.channel, snap.Channel)
	if channelChanged {
		if st.channel != "" {
			st.addChatLine(westwoodChatText("WolChat.c:Left", st.channelName()), westwoodNoticeColor)
		}
		st.channel = snap.Channel
	}
	st.updateRoomRows(snap.RoomUsers, channelChanged)
	st.roomUsers = snap.RoomUsers
	if channelChanged {
		st.setChannelTitle()
		if snap.Channel != "" {
			st.lastChannel = snap.Channel
			st.addChatLine(westwoodChatText("WolChat.c:Joined", st.channelName()), westwoodNoticeColor)
		}
	}
	st.updateRoster(snap, channelChanged)
	for _, line := range snap.Messages {
		if line.Sequence <= st.lastLine {
			continue
		}
		st.lastLine = line.Sequence
		if line.Page {
			if st.consumeIncomingPage(line, snap.Ignored) {
				st.addChatLine(st.formatMessage(line))
				clientPlaySoundSpecial(sound.SoundAwardSpell, 100)
			}
			continue
		}
		name := line.From
		if strings.EqualFold(name, st.profile.Name) {
			name = line.To
		}
		if !snap.Ignored[strings.ToLower(name)] {
			st.addChatLine(st.formatMessage(line))
		}
	}
}

func (st *westwoodLobbyScreen) run(wait strman.ID, fn func(context.Context) westwoodLobbyResult, finish func(error)) bool {
	if st.client == nil || st.request != nil || st.disconnected {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan westwoodLobbyResult)
	st.request = &westwoodLobbyRequest{cancel: cancel, result: result, wait: wait, dialog: st.dialog, finish: finish}
	var closing <-chan struct{}
	if noxClient != nil {
		closing = noxClient.westwoodJoin.closing
	}
	go func() {
		work, stop := context.WithTimeout(ctx, 8*time.Second)
		var reply westwoodLobbyResult
		if closing != nil {
			select {
			case <-closing:
			case <-work.Done():
				reply.err = work.Err()
			}
		}
		if reply.err == nil {
			reply = fn(work)
		}
		stop()
		select {
		case result <- reply:
		case <-ctx.Done():
			closeWestwoodAccount(reply.client)
		}
	}()
	return true
}

func (st *westwoodLobbyScreen) join(id string) bool {
	chat := st.chat
	return st.run(westwoodUpdatingChannels, func(ctx context.Context) westwoodLobbyResult {
		return westwoodLobbyResult{err: chat.Join(ctx, id)}
	}, nil)
}

func (st *westwoodLobbyScreen) loadRooms(enterLobby bool) {
	wait := strman.ID(westwoodUpdatingChannels)
	var next func(error)
	if enterLobby {
		wait = westwoodLoadingChannels
		next = func(err error) {
			if err == nil {
				st.joinDefaultRoom()
			} else {
				st.reportRequestError(err)
			}
		}
	}
	cli, chat := st.client, st.chat
	st.run(wait, func(ctx context.Context) westwoodLobbyResult {
		rooms, err := cli.ListRooms(ctx)
		if err != nil {
			return westwoodLobbyResult{err: err}
		}
		if !enterLobby && chat != nil {
			err = chat.RefreshUsers(ctx)
		}
		return westwoodLobbyResult{rooms: rooms, refreshed: true, err: err}
	}, next)
}

func (st *westwoodLobbyScreen) joinDefaultRoom() {
	if st.chat == nil || len(st.rooms) == 0 {
		return
	}
	for _, room := range st.rooms {
		if strings.EqualFold(room.ID, st.lastChannel) {
			st.join(room.ID)
			return
		}
	}
	st.join(st.chooseInitialWestwoodChatChannel_41E810(noxServer.RandomInt415FA0))
}

// chooseInitialWestwoodChatChannel_41E810 scans the chat list in order and
// draws from the logic stream only after finding every channel full.
func (st *westwoodLobbyScreen) chooseInitialWestwoodChatChannel_41E810(randomInt func(int32, int32) int32) string {
	for _, room := range st.rooms {
		if uint32(westwoodRoomCount(room, st.roomUsers)) < 25 {
			return room.ID
		}
	}
	if len(st.rooms) == 0 {
		return ""
	}
	index := randomInt(0, int32(len(st.rooms))-1)
	return st.rooms[index].ID
}

func (st *westwoodLobbyScreen) games() {
	next := func() {
		changeWOLState_41E300(westwoodPhaseGames)
		st.slideOut(openWestwoodOnlineServers)
	}
	if st.chat == nil {
		next()
		return
	}
	// GAME.EXE 44804E requests a channel leave and keeps the account signed in.
	chat := st.chat
	st.run("", func(ctx context.Context) westwoodLobbyResult {
		return westwoodLobbyResult{err: chat.Leave(ctx)}
	}, func(err error) {
		if err == nil {
			next()
		} else {
			st.reportRequestError(err)
		}
	})
}

func (st *westwoodLobbyScreen) send(action bool) {
	entry := st.root.ChildByID(westwoodLobbyEntry)
	message := gui.EntryFieldValue(entry)
	if message == "" || st.chat == nil {
		return
	}
	// GAME.EXE 446F80 and 447090 ignore a leading line break but send spaces.
	if message[0] == '\n' || message[0] == '\r' {
		gui.SetEntryFieldValue(entry, "")
		return
	}
	// GAME.EXE 446F80 and 447090 send once per marked user in selection order.
	recipients := st.selectedChatUsers()
	if len(recipients) == 0 {
		recipients = []string{""}
	}
	chat := st.chat
	if st.run("", func(ctx context.Context) westwoodLobbyResult {
		var err error
		for _, recipient := range recipients {
			sendErr := chat.Send(ctx, recipient, message, action)
			if err == nil {
				err = sendErr
			}
		}
		return westwoodLobbyResult{err: err}
	}, nil) {
		gui.SetEntryFieldValue(entry, "")
		entry.Focus()
	}
}

func (st *westwoodLobbyScreen) showWait(id strman.ID) bool {
	// GAME.EXE 41F3A0 and 446A20 show the stock Disconnect button while
	// downloading the channel list and joining the selected channel.
	st.closeWestwoodRosterMenu_448380()
	owner := st.root
	if id == westwoodLoadingChannels || id == westwoodServerConnectText {
		// GAME.EXE 0041F416 and 00449990 open these dialogs without an owner.
		owner = nil
	}
	NewDialogWindow(owner, westwoodChatText("Wolchat.c:PleaseWait"), westwoodChatText(id),
		gui.DialogDisconnectButton|gui.DialogCloseOnResponse, nil, nil)
	st.wait = activeModalDialog_69F0A4
	if st.wait == nil {
		return false
	}
	restoreModalDialog_44A4B0()
	st.wait.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if click, ok := ev.(*WindowControlActivated); ok && click.Control.ID() == guiDialogDisconnectID {
			// GAME.EXE 00449D99 starts returning to Login before clearing the wait.
			changeWOLState_41E300(westwoodPhaseDisconnect)
			st.startSlideOut(func() { returnFromWestwoodLobby("") })
			st.cancelRequest()
			return gui.RawEventResp(1)
		}
		return handleModalDialogEvent_449CA0(win, ev)
	})
	st.wait.Focus()
	return true
}

func (st *westwoodLobbyScreen) closeWait() {
	if st.wait != nil && st.wait == activeModalDialog_69F0A4 {
		dismissActiveDialog_44A400()
		st.root.ChildByID(westwoodLobbyEntry).Focus()
	}
	st.wait = nil
}

func (st *westwoodLobbyScreen) cancelRequest() {
	if st.request != nil {
		st.request.cancel()
		st.request = nil
	}
	st.closeWait()
}

func (st *westwoodLobbyScreen) reportRequestError(err error) {
	text := strman.ID("Wol.c:Connectionerror")
	switch {
	case errors.Is(err, xwis.ErrChatNotJoined):
		text = "WolChat.c:NotJoined"
	case errors.Is(err, xwis.ErrChatJoinDenied):
		text = "wolstate.c:channeldoesnotexist"
		st.rebuildWestwoodChannelDirectory_446E60()
	}
	st.addChatLine(westwoodChatText(text), westwoodNoticeColor)
}

// GAME.EXE 00447689 installs this check on the lobby background. A roster
// menu can open or the pointer can move between polling and painting.
func (st *westwoodLobbyScreen) drawWestwoodLobby_4483A0(win *gui.Window, draw *gui.WindowData) int {
	if st.rosterMenu != nil && noxClient.Client != nil && noxClient.Inp != nil {
		st.dismissRosterMenuOutside(noxClient.GetMousePos())
	}
	return drawWindowBackgroundAtOrigin(noxClient.r, win, draw, true)
}

func (st *westwoodLobbyScreen) poll() {
	if st == nil {
		return
	}
	if st.client != nil {
		select {
		case <-st.client.Done():
			st.disconnected = true
		default:
		}
	}
	if st.disconnected && st.anim.State() == gui.AnimInDone && (st.request == nil || !st.request.reconnect) {
		st.closeWait()
		st.closeDialog()
		st.slideOut(func() { returnFromWestwoodLobby("WolDisc.c:LostConnection") })
		return
	}
	if request := st.request; request != nil {
		if request.wait != "" {
			state := st.anim.State()
			// Present the dialog before consuming a reply that may already
			// have arrived during the slide or in the current frame.
			if (state == gui.AnimIn || state == gui.AnimInDone) && !hasModalDialog_44A4A0() && st.showWait(request.wait) {
				return
			}
			if state == gui.AnimIn {
				return
			}
		}
		select {
		case result := <-request.result:
			request.cancel()
			st.request = nil
			if result.refreshed {
				st.rooms = chatRooms(result.rooms)
				if st.chat != nil {
					if snap, changed := st.chat.Snapshot(st.revision); changed {
						// Draw the directory with live counts. Leave the snapshot available
						// for channel, roster and message updates below.
						st.roomUsers = snap.RoomUsers
					}
				}
				if st.root != nil {
					st.rebuildWestwoodChannelDirectory_446E60()
					st.setChannelTitle()
				}
			}
			if st.root != nil && st.anim.State() != gui.AnimOut && (request.dialog == nil || request.dialog == st.dialog) {
				if request.finish != nil {
					request.finish(result.err)
				} else if result.err != nil {
					st.reportRequestError(result.err)
				}
			} else {
				closeWestwoodAccount(result.client)
			}
			if request.reconnect && st.anim.State() == gui.AnimOut {
				// The server-switch dialog stays visible until the old lobby leaves.
				return
			}
			if next := st.request; next == nil || next.wait == "" {
				st.closeWait()
			} else if st.wait != nil && st.wait == activeModalDialog_69F0A4 && next.wait != request.wait {
				if request.wait == westwoodLoadingChannels && next.wait == westwoodUpdatingChannels {
					// GAME.EXE 00446A34 dismisses the directory dialog before
					// opening the channel dialog on the lobby window.
					st.closeWait()
					st.showWait(next.wait)
				} else {
					setModalDialogText_449E30(westwoodChatText(next.wait))
				}
			}
		default:
		}
	}
	if st.root != nil && st.anim.State() != gui.AnimOut {
		if st.findPage != nil {
			st.findPage.poll(time.Now())
		}
		st.updateChat()
	}
}

func (st *westwoodLobbyScreen) handleWestwoodLobbyEvent_447CC0(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st.anim.State() != gui.AnimInDone || st.dialog != nil || hasModalDialog_44A4A0() {
		return nil
	}
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
	case *WindowControlActivated:
		switch ev.Control.ID() {
		case westwoodLobbyFind:
			st.showWestwoodFindPage_448730()
		case 1903:
			st.loadRooms(false)
		case westwoodLobbyOpts:
			st.showWestwoodChatOptions_449280()
		case westwoodLobbyGames:
			st.games()
		case 1906:
			backFromWestwoodLobby()
		case 1913:
			st.send(true)
		case westwoodLobbyServer:
			st.showServers()
		case westwoodLobbyClans:
			st.openWebPage(westwoodClansURL)
		case westwoodLobbyLadder:
			st.openWebPage(westwoodLadderURL)
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
	case *WindowListSelection:
		switch ev.List.ID() {
		case 1908:
			st.chooseChannel_447DA5(ev.List, ev.RowIndex)
			return nil
		case westwoodLobbyUsers:
			return nil // The roster widget already toggled the user in its selection bank.
		}
	case *WindowListSecondaryClick:
		if ev.List.ID() == westwoodLobbyUsers {
			pos := ev.List.GlobalPos().Add(ev.List.Size().Div(2))
			if noxClient != nil && noxClient.Client != nil && noxClient.Inp != nil {
				pos = noxClient.Inp.GetMousePos()
			}
			st.openRosterMenu_447E22(ev.RowIndex, pos)
		}
		return nil
	default:
		if ev.EventCode() == gui.EventEntryCommit { // text entry committed with Enter
			st.send(false)
			return gui.RawEventResp(1)
		}
		return nil
	}
	return gui.RawEventResp(1)
}

func (st *westwoodLobbyScreen) chooseChannel_447DA5(list *gui.Window, row uintptr) {
	if st.chat != nil && row < uintptr(len(st.rooms)) {
		id := st.rooms[row].ID
		label := list.DispatchWindowMessage(&WindowListGetItemText{RowIndex: int(row)})
		text := (*uint16)(gui.EventRespPtr(label))
		if text != nil && *text != 0 && !strings.EqualFold(st.channel, id) && st.join(id) {
			return // The request dialog takes focus, then restores it to the entry.
		}
	}
	st.root.ChildByID(westwoodLobbyEntry).Focus()
}

func (st *westwoodLobbyScreen) releaseWindow() {
	st.closeWestwoodRosterMenu_448380()
	st.closeWait()
	st.closeDialog()
	if render := st.root.GUI().Render(); render != nil {
		render.SetTabWidth(st.previousTabWidth)
	}
	st.anim.Free()
	st.anim = nil
	st.root = nil
}

func closeWestwoodLobby() {
	st := winWestwoodLobby
	winWestwoodLobby = nil
	if st == nil {
		return
	}
	legacy.CancelWOLLadderRequests()
	legacy.CancelWOLGameresUpload()
	st.cancelRequest()
	account := st.client
	if noxClient != nil && noxClient.westwoodJoin.account == account {
		noxClient.westwoodJoin.leave()
	}
	if noxClient != nil && noxClient.westwoodJoin.closing != nil && account != nil {
		closing := noxClient.westwoodJoin.closing
		go func() {
			<-closing
			_ = account.Close()
		}()
	} else {
		closeWestwoodAccount(account)
	}
	if st.root != nil {
		root := st.root
		st.releaseWindow()
		root.Destroy()
	}
}

func (st *westwoodLobbyScreen) slideOut(next func()) {
	if st == nil {
		return
	}
	if state := st.anim.State(); state != gui.AnimInDone && state != gui.AnimIn {
		return
	}
	st.startSlideOut(next)
}

func (st *westwoodLobbyScreen) startSlideOut(next func()) {
	st.closeWestwoodRosterMenu_448380()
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
	winWestwoodLobby.slideOut(func() { returnFromWestwoodLobby("") })
}

func returnFromWestwoodLobby(notice strman.ID) {
	closeWestwoodLobby()
	noxClient.GamePopState()
	if !noxClient.GameStateSwitch() {
		noxClient.GamePopStateUntil(client.StateMainMenu)
		showMainMenuLegacy_4A1C00()
	} else if notice != "" && winWestwoodOnline != nil {
		winWestwoodOnline.message(winWestwoodOnline.root, notice)
	}
}
