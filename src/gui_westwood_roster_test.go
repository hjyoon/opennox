package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWestwoodLobbyMultiselectSendMatchesGameEXE(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Entry, Text string
			Selected          []int
			Actions           [][]any
		}
	}
	data, err := os.ReadFile("testdata/westwood_roster_original_446f80.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 9 {
		t.Fatal("missing GAME.EXE private chat cases")
	}
	for _, tc := range fixture.Cases {
		if len(tc.Selected) == 0 {
			continue
		}
		t.Run(tc.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cli, expectCommand := startWestwoodLobbyTestRelay(t, ctx)
			const channel = "#brin"
			if err := cli.Chat().Join(ctx, channel); err != nil {
				t.Fatal(err)
			}
			expectCommand("JOIN " + channel)
			expectCommand("NAMES " + channel)
			st, list, entry := newWestwoodRosterTestScreen(t)
			st.client, st.chat, st.channel = cli, cli.Chat(), channel
			st.applyChatSnapshot(xwis.ChatSnapshot{Channel: channel, Users: []string{"Alice", "Bob", "Carol"}})

			for _, row := range tc.Selected {
				pos := list.GlobalPos().Add(image.Pt(10, row*11+4))
				list.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: pos})
			}
			gui.SetEntryFieldValue(entry, tc.Text)
			if tc.Entry == "0x447090" {
				action := st.root.ChildByID(1913)
				st.root.DispatchWindowMessage(&WindowControlActivated{Control: action})
			} else {
				st.root.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryCommit, 0, 0))
			}
			if st.request == nil {
				t.Fatal("sending chat did not start a request")
			}
			select {
			case result := <-st.request.result:
				if result.err != nil {
					t.Fatal(result.err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			for _, action := range tc.Actions {
				switch action[0] {
				case "message to user":
					expectCommand("PRIVMSG " + action[1].(string) + " :" + action[2].(string))
				case "action to user":
					expectCommand("PRIVMSG " + action[1].(string) + " :\x01ACTION " + action[2].(string) + "\x01")
				}
			}
			if err := cli.SetLocale(ctx, 20); err != nil {
				t.Fatal(err)
			}
			expectCommand("SETLOCALE 20")
		})
	}
}

func TestWestwoodLobbyRosterRowsMatchGameEXE(t *testing.T) {
	type member struct {
		Name  string
		Flags int
	}
	var fixture struct {
		GameExeSHA256 string
		Viewport      int
		Cases         []struct {
			Name, Operation       string
			InitialUsers          []member
			InitialSelection      []int
			InitialOffset, Offset int
			Changed               *member
			Rows, Recipients      []string
			Colors                []uint32
		}
	}
	raw, err := os.ReadFile("testdata/westwood_roster_rows_original_41f520.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 9 {
		t.Fatal("missing GAME.EXE roster list cases")
	}
	const channel = "#brin"
	snapshot := func(roster []member, reset uint64) xwis.ChatSnapshot {
		snap := xwis.ChatSnapshot{RosterResetRevision: reset, Channel: channel, Operators: make(map[string]bool), Ignored: make(map[string]bool)}
		for _, user := range roster {
			snap.Users = append(snap.Users, user.Name)
			if user.Flags&1 != 0 {
				snap.Operators[strings.ToLower(user.Name)] = true
			}
			if user.Flags&4 != 0 {
				snap.Ignored[strings.ToLower(user.Name)] = true
			}
		}
		slices.SortFunc(snap.Users, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
		return snap
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st, list, _ := newWestwoodRosterTestScreen(t)
			list.GUI().SetListBoxColorLookup(func(index int) (uint32, bool) { return uint32(index), true })
			st.channel = channel
			st.applyChatSnapshot(snapshot(tc.InitialUsers, 1))
			for _, index := range tc.InitialSelection {
				list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListToggleSelection, uintptr(index), 0))
			}
			data := (*gui.ScrollListBoxData)(list.WidgetData)
			if data.ViewportHeight != uint16(fixture.Viewport) {
				t.Fatalf("viewport %d, want %d", data.ViewportHeight, fixture.Viewport)
			}
			data.ScrollOffset = uint16(tc.InitialOffset)

			next := slices.Clone(tc.InitialUsers)
			want := tc.Recipients
			reset := uint64(1)
			switch tc.Operation {
			case "reload":
				reset++
			case "join":
				// Keep the selected nicknames when insertion changes row numbers.
				want = st.selectedChatUsers()
				next = append(next, *tc.Changed)
			case "part":
				next = slices.DeleteFunc(next, func(user member) bool { return user.Name == tc.Changed.Name })
			}
			st.applyChatSnapshot(snapshot(next, reset))
			if got := westwoodRosterTestLabels(list); !slices.Equal(got, tc.Rows) {
				t.Fatalf("roster rows %q, want %q", got, tc.Rows)
			}
			for i, row := range data.AllocatedRows()[:data.ItemCount] {
				if row.TextColor != tc.Colors[i] {
					t.Fatalf("row %d palette %d, want %d", i, row.TextColor, tc.Colors[i])
				}
			}
			if got := st.selectedChatUsers(); !slices.Equal(got, want) || data.ScrollOffset != uint16(tc.Offset) {
				t.Fatalf("selection %q, offset %d; want %q, %d", got, data.ScrollOffset, want, tc.Offset)
			}
		})
	}
}

func TestWestwoodLobbyRosterMenuMatchesGameEXE(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Command         string
			Row                   int
			InitialIgnored, Shown bool
			Visible               bool
			Flags                 []int
			Colors                []uint32
			Selected              []int
			Actions               [][]any
		}
	}
	raw, err := os.ReadFile("testdata/westwood_roster_ignore_original_446ae0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 5 {
		t.Fatal("missing GAME.EXE roster menu cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cli, expectCommand := startWestwoodLobbyTestRelay(t, ctx, "Bob")
			const channel = "#brin"
			if err := cli.Chat().Join(ctx, channel); err != nil {
				t.Fatal(err)
			}
			expectCommand("JOIN " + channel)
			expectCommand("NAMES " + channel)
			require.Eventually(t, func() bool {
				snap, _ := cli.Chat().Snapshot(^uint64(0))
				return slices.Equal(snap.Users, []string{"Bob", "TestNox"})
			}, time.Second, time.Millisecond)
			st, list, entry := newWestwoodRosterTestScreen(t)
			st.client, st.chat, st.channel = cli, cli.Chat(), channel
			st.profile.Name = "TestNox"
			list.GUI().SetListBoxColorLookup(func(index int) (uint32, bool) { return uint32(index), true })
			if tc.InitialIgnored {
				st.chat.ToggleIgnore("Bob")
			}
			st.updateChat()
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListToggleSelection, 1, 0))

			y := tc.Row*11 + 4
			if tc.Row < 0 {
				y = 26 // Empty space inside the roster, below its two populated rows.
			}
			right := list.GlobalPos().Add(image.Pt(12, y))
			list.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_RIGHT_UP, Pos: right})
			if shown := st.rosterMenu != nil; shown != tc.Shown {
				t.Fatalf("menu opened = %t, want %t", shown, tc.Shown)
			}
			switch tc.Command {
			case "choose":
				button := st.rosterMenu.LastChild()
				pos := button.GlobalPos().Add(image.Pt(8, 8))
				button.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: pos})
				button.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: pos})
			case "leave":
				origin, size := st.rosterMenu.GlobalPos(), st.rosterMenu.Size()
				for _, pos := range []image.Point{origin, origin.Add(image.Pt(size.X, 0)), origin.Add(image.Pt(0, size.Y))} {
					st.dismissRosterMenuOutside(pos)
					if st.rosterMenu == nil {
						t.Fatalf("menu closed while the pointer was on its border at %v", pos)
					}
				}
				st.dismissRosterMenuOutside(image.Pt(0, 0))
			}
			if visible := st.rosterMenu != nil; visible != tc.Visible {
				t.Fatalf("menu remains open = %t, want %t", visible, tc.Visible)
			}
			if tc.Shown && !tc.Visible && st.root.GUI().Focused() != entry {
				t.Fatal("closing the roster menu did not refocus the entry")
			}
			snap, _ := st.chat.Snapshot(^uint64(0))
			data := (*gui.ScrollListBoxData)(list.WidgetData)
			for i, name := range snap.Users {
				if ignored := snap.Ignored[strings.ToLower(name)]; ignored != (tc.Flags[i]&4 != 0) {
					t.Fatalf("%s ignored = %t, want %t", name, ignored, tc.Flags[i]&4 != 0)
				}
				if color := data.AllocatedRows()[i].TextColor; color != tc.Colors[i] {
					t.Fatalf("row %d palette %d, want %d", i, color, tc.Colors[i])
				}
			}
			var selected []string
			for _, i := range tc.Selected {
				selected = append(selected, snap.Users[i])
			}
			if got := st.selectedChatUsers(); !slices.Equal(got, selected) {
				t.Fatalf("selected %q, want %q", got, selected)
			}
			wantNotice := slices.ContainsFunc(tc.Actions, func(action []any) bool { return action[0] == "notice" })
			log := (*gui.ScrollListBoxData)(st.root.ChildByID(1907).WidgetData)
			if notice := log.ItemCount != 0; notice != wantNotice {
				t.Fatalf("notice shown = %t, want %t", notice, wantNotice)
			}
		})
	}
}

func TestWestwoodRosterCloseKeepsActiveDialogFocus_447600(t *testing.T) {
	st, _, entry := newWestwoodRosterTestScreen(t)
	g := entry.GUI()
	dialog := gui.NewEntryFieldRaw(g, nil, gui.StatusEnabled, 10, 10, 80, 14,
		&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 16})
	previous := activeModalDialog_69F0A4
	t.Cleanup(func() { activeModalDialog_69F0A4 = previous })
	activeModalDialog_69F0A4 = dialog
	dialog.Focus()
	if g.Focused() != dialog {
		t.Fatal("dialog did not take focus")
	}
	st.rosterMenu = g.NewWindowRaw(st.root, gui.StatusEnabled, 20, 20, 80, 20, nil)

	st.closeWestwoodRosterMenu_448380()

	if st.rosterMenu != nil || g.Focused() != dialog {
		t.Fatal("closing the roster menu changed focus while a dialog was active")
	}
}

func TestWestwoodLobbyRosterMenuBeforeBackground4483A0(t *testing.T) {
	st, _, entry := newWestwoodRosterTestScreen(t)
	g := st.root.GUI()
	logger := slog.Default()
	inp := input.New(logger, &consoleEntryTestInput{}, false, 0)
	inp.SetMouseBounds(image.Rect(0, 0, 640, 480))
	r := NewNoxRender(noxrender.NewRender(nil, nil))
	t.Cleanup(r.Part.Free)
	r.SetData(&noxrender.RenderData{})
	frame := noximage.NewImage16(image.Rect(0, 0, 640, 480))
	r.SetPixBuffer(frame)
	oldClient := noxClient
	t.Cleanup(func() { noxClient = oldClient })
	noxClient = &Client{Client: &client.Client{GUI: g, Inp: inp}, r: r}
	st.root.SetDraw(st.drawWestwoodLobby_4483A0)
	st.root.DrawData().BgColorVal = noxcolor.Transparent32RGBA5551
	st.rosterMenu = g.NewWindowRaw(st.root, gui.StatusEnabled, 20, 20, 80, 20, nil)
	const initial = uint16(0x3df7)
	frame.Pix[0] = initial
	inp.ChangeMousePos(image.Pt(101, 40), true)
	st.poll()
	if st.rosterMenu == nil {
		t.Fatal("update consumed the mouse position before the draw callback")
	}
	inp.ChangeMousePos(image.Pt(100, 40), true)
	st.root.Draw()
	if st.rosterMenu == nil || frame.Pix[0] != initial {
		t.Fatal("pointer on the inclusive edge closed the menu or painted a transparent background")
	}
	// Focus changes synchronously. Widget cleanup is deferred to the end
	// of the GUI pass and cannot establish when the menu was dismissed.
	entry.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event == gui.WindowFocusGained && (st.rosterMenu != nil || frame.Pix[0] != initial) {
			t.Error("expected the menu to close and focus to return before the background draw")
		}
		return gui.EntryFieldProcPre(win, event)
	})
	inp.ChangeMousePos(image.Pt(101, 40), true)
	st.root.DrawData().BgColorVal = 0x12345678
	st.root.Draw()
	if st.rosterMenu != nil || g.Focused() != entry || frame.Pix[0] != (initial&0xfbde)>>1 {
		t.Fatalf("menu %p, focus %p, first pixel %#x", st.rosterMenu, g.Focused(), frame.Pix[0])
	}
}

func TestWestwoodLobbyRosterUpdateAtCapacity(t *testing.T) {
	st, list, _ := newWestwoodRosterTestScreen(t)
	st.channel = "#brin"
	snap := xwis.ChatSnapshot{Channel: st.channel}
	for i := range 16 {
		snap.Users = append(snap.Users, fmt.Sprintf("User%02d", i))
	}
	st.applyChatSnapshot(snap)
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListToggleSelection, 0, 0))
	snap.Users = slices.Insert(slices.Clone(snap.Users[:15]), 0, "Alice")
	st.applyChatSnapshot(snap)
	var want []string
	for _, name := range snap.Users {
		want = append(want, " "+name)
	}
	if got := westwoodRosterTestLabels(list); !slices.Equal(got, want) {
		t.Fatalf("roster rows %q, want %q", got, want)
	}
	if got := st.selectedChatUsers(); !slices.Equal(got, []string{"User00"}) {
		t.Fatalf("selected %q, want User00", got)
	}
}

func westwoodRosterTestLabels(list *gui.Window) []string {
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	rows := data.AllocatedRows()[:data.ItemCount]
	labels := make([]string, len(rows))
	for i := range rows {
		labels[i] = alloc.GoString16S(rows[i].Text[:])
	}
	return labels
}

func newWestwoodRosterTestScreen(t *testing.T) (*westwoodLobbyScreen, *gui.Window, *gui.Window) {
	t.Helper()
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	chat := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 38, 30, 350, 300,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 16, LineHeight: 10})
	chat.SetID(1907)
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 404, 168, 195, 30,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
		&gui.ScrollListBoxData{Capacity: 16, LineHeight: 10, MultiSelect: 1})
	list.SetID(westwoodLobbyUsers)
	list.SetInputProc(handleWestwoodLobbyListInput_447BF0)
	entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
		&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 80})
	entry.SetID(westwoodLobbyEntry)
	root.GUI().NewWindowRaw(root, gui.StatusEnabled, 400, 412, 30, 16, nil).SetID(1913)
	st := &westwoodLobbyScreen{root: root}
	st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
	t.Cleanup(st.anim.Free)
	t.Cleanup(st.cancelRequest)
	st.anim.SetState(gui.AnimInDone)
	root.SetMessageProc(st.handleWestwoodLobbyEvent_447CC0)
	return st, list, entry
}
