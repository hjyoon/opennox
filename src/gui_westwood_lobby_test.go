package opennox

import (
	"testing"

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
		st.showRooms()
		data := (*gui.ScrollListBoxData)(list.WidgetData)
		if got := alloc.GoString16S(data.Items.Text[:]); got != tc.want {
			t.Errorf("channel row = %q, want %q", got, tc.want)
		}
		if got := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0))); got != 0 {
			t.Errorf("selected row = %d, want 0", got)
		}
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
	list.SetInputProc(westwoodLobbyListInput)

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
