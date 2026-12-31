package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldRefreshDialogsMatchOriginal(t *testing.T) {
	const child = "OPENNOX_TEST_NOX_WORLD_REFRESH_DIALOGS"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNoxWorldRefreshDialogsMatchOriginal$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Nox World dialog comparison failed: %v\n%s", err, output)
		}
		return
	}

	type dialogSnapshot struct {
		Owner       uint
		Title, Body string
		Flags       gui.DialogFlags
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                                  string
			Online, Blocked, SawRooms, Disconnect bool
			Visible                               bool
			WOLState                              int
			Dialog                                *dialogSnapshot
			Startup, Completion                   [][]any
		}
	}
	data, err := os.ReadFile("testdata/nox_world_refresh_dialog_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 5 {
		t.Fatal("missing original Nox World refresh dialog cases")
	}

	t.Chdir(t.TempDir())
	if err := os.Mkdir("window", 0o700); err != nil {
		t.Fatal(err)
	}
	var window strings.Builder
	window.WriteString("WINDOW\n4000 0 0 180 90 USER;\nSTATUS = ENABLED;\nCHILD\n")
	for id := 4001; id <= 4010; id++ {
		kind, status, data := "USER", "ENABLED+HIDDEN", ""
		if id == guiDialogTitleID || id == guiDialogTextID {
			kind, status, data = "STATICTEXT", "ENABLED", "DATA = 1 0 WindowDir:Blank;\n"
		}
		fmt.Fprintf(&window, "WINDOW\n%d 0 0 100 20 %s;\nSTATUS = %s;\n%sEND\n", id, kind, status, data)
	}
	window.WriteString("END\nEND\n")
	if err := os.WriteFile("window/dlg.wnd", []byte(window.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog := []byte(`{"entries":[
		{"id":"WindowDir:Blank","vals":[{"str":""}]},
		{"id":"Wolchat.c:PleaseWait","vals":[{"str":"Wolchat.c:PleaseWait"}]},
		{"id":"noxworld.c:LoadingGames","vals":[{"str":"noxworld.c:LoadingGames"}]},
		{"id":"Wolchat.c:LoadingChannels","vals":[{"str":"Download..."}]},
		{"id":"Wolchat.c:UpdatingChannels","vals":[{"str":"Updating..."}]},
		{"id":"WolChat.c:NoChannel","vals":[{"str":"%s"}]},
		{"id":"WolChat.c:messageTitle","vals":[{"str":"%s: %s"}]},
		{"id":"WolChat.c:Joined","vals":[{"str":"You have joined the %s channel."}]}
	]}`)
	if err := os.WriteFile("fixtures.json", catalog, 0o600); err != nil {
		t.Fatal(err)
	}
	strMan = strman.New()
	if err := strMan.ReadJSON("fixtures.json"); err != nil {
		t.Fatal(err)
	}
	log := slog.Default()
	s := server.New(log, nil, strMan)
	t.Cleanup(s.Close)
	noxServer = &Server{Server: s}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			renderer := noxrender.NewRender(log, nil)
			g := gui.New(renderer)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: s, Log: log}, r: NewNoxRender(renderer)}
			noxClient.GameAddStateCode(client.StateMainMenu)
			if tc.Online {
				noxClient.GameAddStateCode(westwoodOnlineState)
				noxClient.GameAddStateCode(westwoodLobbyState)
				winWestwoodLobby = &westwoodLobbyScreen{}
			}
			noxClient.GameAddStateCode(client.StateServerList)
			legacy.SetWOLStateWord_655408(8)
			legacy.SetLobbyHostSelectionActive_69B55C(0)
			legacy.SetLobbyJoinPending_69B558(0)
			legacy.SetWOLServerRecordReady_69B560(0)
			legacy.StoreServerBrowserFilter_489FF0(int32(bool2int(tc.Online)), 0, legacy.WOLServerFilter{})

			var now uint64 = 1<<32 - 461
			legacy.PlatformTicks = func() uint64 { return now }
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, noxWorldWindowProc)
			root.SetID(10000)
			info := g.NewWindowRaw(root, gui.StatusEnabled|gui.StatusHidden, 0, 0, 50, 40, nil)
			infoList := g.NewWindowRaw(info, gui.StatusEnabled, 0, 0, 50, 40, nil)
			infoList.SetID(10034)
			list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 130, 60,
				&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 8, LineHeight: 10})
			list.SetID(10037)
			var cleared []uint
			infoList.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventListClear {
					cleared = append(cleared, w.ID())
				}
				return nil
			})
			var publishedWithWait []bool
			list.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				switch event.EventCode() {
				case gui.EventListClear:
					cleared = append(cleared, w.ID())
				case gui.EventListAddText:
					publishedWithWait = append(publishedWithWait, activeModalDialog_69F0A4 != nil)
				}
				return gui.ScrollListBoxProcPre(w, event)
			})
			ctxStarted := make(chan context.Context, 1)
			st := &noxWorldNativeState{
				root: root, list: list, info: info, infoList: infoList, online: tc.Online, selected: -1,
				results: make(chan noxWorldDiscoveryResult, 1),
				discover: func(ctx context.Context, _ *slog.Logger) ([]discover.Server, error) {
					ctxStarted <- ctx
					<-ctx.Done()
					return nil, ctx.Err()
				},
			}
			st.anim = gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			st.anim.SetState(gui.AnimInDone)
			t.Cleanup(st.anim.Free)
			t.Cleanup(func() {
				if st.cancel != nil {
					st.cancel()
				}
				dismissActiveDialog_44A400()
				winWestwoodLobby, noxWorldNative = nil, nil
			})
			noxWorldNative = st

			if tc.Blocked {
				blocker := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 60, nil)
				activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = blocker, root
				st.startRefresh()
				if !st.refreshDeferred || st.cancel != nil || activeModalDialog_69F0A4 != blocker {
					t.Error("an active modal did not defer the new search")
				}
				return
			}

			st.startRefresh()
			var wantCleared []uint
			for _, event := range tc.Startup {
				if event[0] == "clear" {
					wantCleared = append(wantCleared, uint(event[1].(float64)))
				}
			}
			if !slices.Equal(cleared, wantCleared) {
				t.Errorf("refresh clear order %v, want %v", cleared, wantCleared)
			}
			var ctx context.Context
			select {
			case ctx = <-ctxStarted:
			case <-time.After(time.Second):
				t.Fatal("server discovery did not start")
			}
			wait := activeModalDialog_69F0A4
			if wait == nil || g.StackHead() != wait {
				t.Fatal("the actual refresh did not stack a wait dialog")
			}
			label := func(id uint) string {
				widget := (*gui.StaticTextData)(wait.ChildByID(id).WidgetData)
				return alloc.GoString16(widget.Text)
			}
			got := dialogSnapshot{Title: label(guiDialogTitleID), Body: label(guiDialogTextID),
				Flags: gui.DialogFlags(memmap.Uint32(0x5D4594, modalDialogFlagsOffset_69F0B4))}
			if modalDialogOwner_69F0A8 != nil {
				got.Owner = modalDialogOwner_69F0A8.ID()
			}
			if got != *tc.Dialog {
				t.Errorf("dialog = %+v, want %+v", got, *tc.Dialog)
			}
			button := wait.ChildByID(guiDialogDisconnectID)
			if visible := !button.GetFlags().IsHidden(); visible != tc.Dialog.Flags.Has(gui.DialogDisconnectButton) {
				t.Errorf("Disconnect visible = %t", visible)
			}

			if tc.Disconnect {
				returnStarted := false
				oldSound := legacy.ClientPlaySoundSpecial
				t.Cleanup(func() { legacy.ClientPlaySoundSpecial = oldSound })
				legacy.ClientPlaySoundSpecial = func(id sound.ID, _ int) {
					if id == sound.SoundShellSlideOut {
						returnStarted = st.anim.State() == gui.AnimOut && activeModalDialog_69F0A4 == wait
					}
				}
				wait.DispatchWindowMessage(&WindowControlActivated{Control: button})
				if !returnStarted || noxClient.GameGetStateCode() != westwoodOnlineState {
					t.Error("Disconnect did not start the login return before closing the dialog")
				}
				if winWestwoodLobby != nil {
					t.Error("Disconnect left the signed-in lobby active")
				}
			} else {
				var rooms []discover.Server
				if tc.SawRooms {
					rooms = []discover.Server{{Game: lobby.Game{Name: "room", Address: "192.0.2.1", Port: 18590}}}
				}
				st.results <- noxWorldDiscoveryResult{generation: st.generation, servers: rooms}
				now += 1001
				st.pollDiscovery()
				if activeModalDialog_69F0A4 != wait {
					t.Error("the first draw did not retain the wait dialog")
				}
				st.pollDiscovery()
			}
			var wantPublication []bool
			if tc.SawRooms {
				wantPublication = []bool{tc.Completion[0][0] == "rows"}
			}
			if !slices.Equal(publishedWithWait, wantPublication) {
				t.Errorf("publication while waiting = %v, want %v", publishedWithWait, wantPublication)
			}
			if visible := activeModalDialog_69F0A4 != nil; visible != tc.Visible || ctx.Err() == nil ||
				legacy.WOLState_41E2F0() != tc.WOLState {
				t.Errorf("dialog visible = %t, discovery = %v, WOL state = %d",
					visible, ctx.Err(), legacy.WOLState_41E2F0())
			}
		})
	}
	t.Run("Westwood lobby downloads then rejoins a channel", testWestwoodLobbyWaits)
}

func testWestwoodLobbyWaits(t *testing.T) {
	for _, tc := range []struct{ name, previous, joined string }{
		{"first visit", "", "Brin"},
		{"returning from games", "#Lob_37_1", "Ix"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			account, expect := startWestwoodLobbyTestRelay(t, ctx)
			log := slog.Default()
			renderer := noxrender.NewRender(log, nil)
			g := gui.New(renderer)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: noxServer.S(), Log: log}, r: NewNoxRender(renderer)}
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			newList := func(id uint) *gui.Window {
				list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 180, 100,
					&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 16, LineHeight: 10})
				list.SetID(id)
				return list
			}
			messages, rooms := newList(1907), newList(1908)
			newList(westwoodLobbyUsers)
			for _, id := range []uint{1903, 1913, 1916} {
				g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 10, nil).SetID(id)
			}
			entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
				&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 40})
			entry.SetID(westwoodLobbyEntry)
			st := westwoodLobbyScreen{root: root, client: account, chat: account.Chat(), lastChannel: tc.previous,
				profile: westwoodProfile{Name: "TestNox"}}
			st.anim = gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			t.Cleanup(st.anim.Free)
			t.Cleanup(st.cancelRequest)
			st.anim.SetState(gui.AnimIn)
			st.loadRooms(true)
			expect("LIST -1 37")
			st.poll()
			wait := st.wait
			text := func() string {
				data := (*gui.StaticTextData)(st.wait.ChildByID(guiDialogTextID).WidgetData)
				return alloc.GoString16(data.Text)
			}
			require.NotNil(t, wait)
			require.Nil(t, modalDialogOwner_69F0A8)
			require.Equal(t, "Download...", text())
			require.False(t, wait.ChildByID(guiDialogDisconnectID).GetFlags().IsHidden())
			closed := false
			wait.AddCleanup(func() { closed = true })
			st.anim.SetState(gui.AnimInDone)
			until := func(done func() bool) {
				t.Helper()
				for !done() && ctx.Err() == nil {
					st.poll()
					time.Sleep(time.Millisecond)
				}
				require.True(t, done(), "lobby did not reach the expected state")
			}
			until(func() bool { return st.request != nil && st.request.wait == westwoodUpdatingChannels })
			g.FreeDestroyed()
			require.True(t, closed)
			require.Same(t, root, modalDialogOwner_69F0A8)
			require.Equal(t, "Updating...", text())
			require.False(t, st.wait.ChildByID(guiDialogDisconnectID).GetFlags().IsHidden())
			room := st.rooms[0]
			wantRows := []string{"Brin\t4", "Ix\t2", "Dun Mir\t0"}
			if tc.previous != "" {
				room = st.rooms[1]
				wantRows = []string{"Brin\t3", "Ix\t3", "Dun Mir\t0"}
			}
			expect("JOIN " + room.ID)
			expect("NAMES " + room.ID)
			until(func() bool { return st.request == nil && st.channel != "" })
			require.Nil(t, st.wait)
			require.Same(t, entry, g.Focused())
			require.Equal(t, tc.joined, st.channelName())
			// Check the live count after the join reply has added this player.
			rows := (*gui.ScrollListBoxData)(rooms.WidgetData)
			require.EqualValues(t, len(wantRows), rows.ItemCount)
			for i, name := range wantRows {
				require.Equal(t, name, alloc.GoString16S(rows.AllocatedRows()[i].Text[:]))
			}
			lines := (*gui.ScrollListBoxData)(messages.WidgetData)
			require.EqualValues(t, 1, lines.ItemCount)
			require.Equal(t, "You have joined the "+tc.joined+" channel.", alloc.GoString16S(lines.AllocatedRows()[0].Text[:]))
		})
	}
}
