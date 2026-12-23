package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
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
		snap := xwis.ChatSnapshot{RosterResetRevision: reset, Channel: channel, Operators: make(map[string]bool)}
		for _, user := range roster {
			snap.Users = append(snap.Users, user.Name)
			if user.Flags&1 != 0 {
				snap.Operators[strings.ToLower(user.Name)] = true
			}
		}
		slices.SortFunc(snap.Users, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
		return snap
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st, list, _ := newWestwoodRosterTestScreen(t)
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
			if got := st.selectedChatUsers(); !slices.Equal(got, want) || data.ScrollOffset != uint16(tc.Offset) {
				t.Fatalf("selection %q, offset %d; want %q, %d", got, data.ScrollOffset, want, tc.Offset)
			}
		})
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
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 404, 168, 195, 30,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
		&gui.ScrollListBoxData{Capacity: 16, LineHeight: 10, MultiSelect: 1})
	list.SetID(1909)
	list.SetInputProc(westwoodLobbyListInput)
	entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
		&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 80})
	entry.SetID(westwoodLobbyEntry)
	root.GUI().NewWindowRaw(root, gui.StatusEnabled, 400, 412, 30, 16, nil).SetID(1913)
	st := &westwoodLobbyScreen{root: root}
	st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
	t.Cleanup(st.anim.Free)
	t.Cleanup(st.cancelRequest)
	st.anim.SetState(gui.AnimInDone)
	root.SetMessageProc(st.proc)
	return st, list, entry
}
