package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWestwoodLobbyChannelCountRows(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 400, 28, 200, 120,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 3})
	list.SetID(1908)
	st := &westwoodLobbyScreen{root: root}
	for _, tc := range []struct {
		room xwis.Room
		live map[string]int
		want string
	}{
		{xwis.Room{ID: "#brin", Name: "Brin", Users: 12}, nil, "Brin\t12"},
		{xwis.Room{ID: "#Ix", Name: "Ix", Users: 2}, map[string]int{"#ix": 0}, "Ix\t0"},
		{xwis.Room{ID: "#dun_mir", Name: "Dun Mir", Users: 1}, map[string]int{"#dun_mir": 2}, "Dun Mir\t2"},
	} {
		st.rooms, st.roomUsers, st.channel = []xwis.Room{tc.room}, tc.live, tc.room.ID
		st.rebuildWestwoodChannelDirectory_446E60()
		data := (*gui.ScrollListBoxData)(list.WidgetData)
		if got := alloc.GoString16S(data.Items.Text[:]); got != tc.want {
			t.Errorf("channel row = %q, want %q", got, tc.want)
		}
		if got := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListGetSelection, 0, 0))); got != -1 {
			t.Errorf("selected row = %d after rebuilding the directory, want -1", got)
		}
	}
}

func TestWestwoodLobbyChannelRowsMatchOriginal41F230(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Viewport      int
		Labels        []string
		Cases         []struct {
			Name, Kind                              string
			Joined, InitialSelection, InitialOffset int
			Change, Selection, Offset               int
			Rows                                    []string
		}
	}
	data, err := os.ReadFile("testdata/westwood_room_list_original_41f230.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 6 {
		t.Fatal("missing GAME.EXE channel list cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			for _, id := range []uint{1907, 1908, 1909} {
				list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 195, fixture.Viewport,
					&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
					&gui.ScrollListBoxData{Capacity: 16, LineHeight: 10, OwnsScrollbar: 1})
				list.SetID(id)
			}
			for _, id := range []uint{1903, 1913, 1916} {
				g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 100, 20, nil).SetID(id)
			}
			rooms := make([]xwis.Room, len(fixture.Labels))
			for i, label := range fixture.Labels {
				rooms[i] = xwis.Room{ID: fmt.Sprintf("#lobby_%d", i), Name: label, Users: i + 1}
			}
			st := westwoodLobbyScreen{root: root, rooms: rooms, channel: rooms[tc.Joined].ID}
			st.rebuildWestwoodChannelDirectory_446E60()
			list := root.ChildByID(1908)
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(tc.InitialSelection), 0))
			listData := (*gui.ScrollListBoxData)(list.WidgetData)
			listData.ScrollOffset = uint16(tc.InitialOffset)

			wantRows, wantSelection, wantOffset := tc.Rows, tc.Selection, tc.Offset
			if tc.Kind == "directory" {
				st.rebuildWestwoodChannelDirectory_446E60()
			} else {
				snapshot := xwis.ChatSnapshot{Channel: st.channel, RoomUsers: make(map[string]int)}
				changed := tc.Joined
				if tc.Kind == "replace neighbor" {
					// An independent count from the relay keeps the current selection and viewport.
					changed--
					wantSelection, wantOffset = tc.InitialSelection, tc.InitialOffset
				}
				count := rooms[changed].Users + tc.Change
				snapshot.RoomUsers[rooms[changed].ID] = count
				if count == 0 {
					// Preserve the empty channel while the relay continues advertising it.
					snapshot.Channel = ""
					wantRows = slices.Insert(slices.Clone(tc.Rows), changed, rooms[changed].Name+"\t0")
					wantOffset = tc.InitialOffset
				}
				st.applyChatSnapshot(snapshot)
			}
			var rows []string
			for _, item := range listData.AllocatedRows()[:listData.ItemCount] {
				rows = append(rows, alloc.GoString16S(item.Text[:]))
			}
			selected := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListGetSelection, 0, 0)))
			if !slices.Equal(rows, wantRows) || selected != wantSelection || int(listData.ScrollOffset) != wantOffset {
				t.Fatalf("rows %q, selection %d, offset %d; want %q, %d, %d", rows, selected, listData.ScrollOffset, wantRows, wantSelection, wantOffset)
			}
		})
	}
}

func TestWestwoodLobbyWheelMissingControls447BF0(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 90, 30,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
		&gui.ScrollListBoxData{Capacity: 6, LineHeight: 10})
	list.SetInputProc(handleWestwoodLobbyListInput_447BF0)
	list.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == 0x4007 {
			t.Error("missing arrow sent a click notification")
		}
		return nil
	})
	data := list.WidgetData
	defer func() {
		list.WidgetData = data
		list.SetMessageProc(gui.ScrollListBoxProcPre)
	}()
	for range 2 {
		for _, wheel := range []input.MouseStateCode{input.NOX_MOUSE_WHEEL_UP, input.NOX_MOUSE_WHEEL_DOWN} {
			if got := list.DispatchInputEvent(gui.AsWindowEvent(int(wheel), 0, 0)); got != nil {
				t.Errorf("wheel %d with incomplete controls returned %v", wheel, got)
			}
		}
		list.WidgetData = nil
	}
}

func TestWestwoodLobbyWheelKeepsSelection(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
	draw := gui.WindowData{Window: root, Style: gui.StyleScrollListBox}
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 90, 30, &draw,
		&gui.ScrollListBoxData{Capacity: 6, LineHeight: 10, OwnsScrollbar: 1})
	for range 6 {
		gui.AddScrollListBoxLine(list, "channel")
	}
	list.DispatchWindowMessage(gui.AsWindowEvent(0x4013, 0, 0))
	list.SetInputProc(handleWestwoodLobbyListInput_447BF0)

	for _, step := range []struct {
		event  input.MouseStateCode
		offset uint16
	}{
		{input.NOX_MOUSE_WHEEL_DOWN, 12},
		{input.NOX_MOUSE_WHEEL_DOWN, 23},
		{input.NOX_MOUSE_WHEEL_UP, 12},
	} {
		list.DispatchInputEvent(gui.AsWindowEvent(int(step.event), 0, 0))
		data := (*gui.ScrollListBoxData)(list.WidgetData)
		if data.ScrollOffset != step.offset {
			t.Fatalf("wheel %d: offset=%d, want %d", step.event, data.ScrollOffset, step.offset)
		}
		if selected := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0))); selected != 0 {
			t.Fatalf("wheel %d changed selection to %d", step.event, selected)
		}
	}
}

func TestWestwoodLobbyPublicEntryMatchesOriginal446F80(t *testing.T) {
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
		t.Fatal("missing GAME.EXE roster and message cases")
	}
	for _, tc := range fixture.Cases {
		if tc.Entry != "0x446f80" || len(tc.Selected) != 0 {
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
			g := gui.New(nil)
			defer g.DestroyAll()
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
				&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 40})
			entry.SetID(westwoodLobbyEntry)
			st := westwoodLobbyScreen{root: root, client: cli, chat: cli.Chat(), channel: channel}
			st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
			defer st.anim.Free()
			defer st.cancelRequest()
			st.anim.SetState(gui.AnimInDone)
			root.SetMessageProc(st.handleWestwoodLobbyEvent_447CC0)
			gui.SetEntryFieldValue(entry, tc.Text)
			root.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryCommit, 0, 0))
			if got := gui.EntryFieldValue(entry); got != "" {
				t.Fatalf("entry after submitting %q = %q, want empty", tc.Text, got)
			}

			for _, action := range tc.Actions {
				if action[0] != "public message" {
					continue
				}
				if st.request == nil {
					t.Fatalf("message %q was skipped", tc.Text)
				}
				select {
				case result := <-st.request.result:
					if result.err != nil {
						t.Fatal(result.err)
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				expectCommand("PRIVMSG " + channel + " :" + action[1].(string))
				return
			}
			if st.request != nil {
				t.Fatalf("message %q started a request", tc.Text)
			}
		})
	}
}

func TestWestwoodLobbyMessagePalette(t *testing.T) {
	st := &westwoodLobbyScreen{profile: westwoodProfile{Name: "TestNox"}}
	for _, tc := range []struct {
		name string
		line xwis.ChatMessage
		want int
	}{
		{"public message", xwis.ChatMessage{From: "Alice", Text: "Hello"}, 6},
		{"own message", xwis.ChatMessage{From: "TestNox", Text: "Hello"}, 6},
		{"private message", xwis.ChatMessage{From: "Alice", To: "TestNox", Text: "Hello"}, 7},
		{"own private message", xwis.ChatMessage{From: "TestNox", To: "Alice", Text: "Hello"}, 7},
		{"public emote", xwis.ChatMessage{From: "Alice", Text: "waves", Action: true}, 13},
		{"private emote", xwis.ChatMessage{From: "Alice", To: "TestNox", Text: "waves", Action: true}, 13},
		{"own private emote", xwis.ChatMessage{From: "TestNox", To: "Alice", Text: "waves", Action: true}, 13},
		{"page", xwis.ChatMessage{From: "Alice", Text: "Hello", Page: true}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := st.formatMessage(tc.line); got != tc.want {
				t.Fatalf("palette index = %d, want %d", got, tc.want)
			}
		})
	}
}
