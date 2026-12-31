package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"net/netip"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func noxWorldTestLocalize(id string) string { return "[" + id + "]" }

func TestNoxWorldAndWestwoodListInputMatchesOriginal438EF0(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Address string
			MultiSelect   uint32
			Response      int
			Selection     *int
			Notifications [][2]int
		}
	}
	raw, err := os.ReadFile("testdata/lobby_list_input_original_438ef0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original {
		t.Fatal("missing original lobby list input fixture")
	}

	tested := 0
	for _, tc := range fixture.Cases {
		if tc.Address != "00438ef0" && tc.Address != "00447bf0" {
			continue
		}
		tested++
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			var list *gui.Window
			var notifications [][2]int
			owner := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
				if e.EventCode() == gui.EventListSelection {
					window, row := e.EventArgsC()
					if window != uintptr(list.C()) {
						t.Errorf("notification sent list %#x, want %p", window, list.C())
					}
					notifications = append(notifications, [2]int{e.EventCode(), int(int32(row))})
				}
				return nil
			})
			draw := gui.WindowData{Style: gui.StyleScrollListBox, Window: owner}
			list = gui.NewScrollListBoxRaw(g, owner, gui.StatusEnabled, 10, 15, 52, 21, &draw,
				&gui.ScrollListBoxData{Capacity: 4, LineHeight: 9})
			if list == nil {
				t.Fatal("could not create list box")
			}
			for range 3 {
				gui.AddScrollListBoxLine(list, "row")
			}
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
			if tc.Address == "00438ef0" {
				st := &noxWorldNativeState{root: owner, list: list}
				list.SetInputProc(st.handleGameListInput_438EF0)
			} else {
				list.SetInputProc(handleWestwoodLobbyListInput_447BF0)
			}
			(*gui.ScrollListBoxData)(list.WidgetData).MultiSelect = tc.MultiSelect
			got := gui.EventRespInt(list.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyDown, Pressed: true}))
			if got != tc.Response || !slices.Equal(notifications, tc.Notifications) {
				t.Errorf("response %d and notifications %v, want %d and %v", got, notifications, tc.Response, tc.Notifications)
			}
			if tc.Selection != nil && gui.ScrollListBoxSelection(list) != *tc.Selection {
				t.Errorf("selected row %d, want %d", gui.ScrollListBoxSelection(list), *tc.Selection)
			}
		})
	}
	if tested != 3 {
		t.Fatalf("tested %d lobby list inputs, want 3", tested)
	}
}

func TestNoxWorldWheelScrollsAllColumns(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, noxWorldWindowProc)
	master := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 100, 60,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{})
	st := &noxWorldNativeState{root: root, list: master, selected: -1}
	previous := noxWorldNative
	noxWorldNative = st
	t.Cleanup(func() { noxWorldNative = previous })
	st.up = g.NewWindowRaw(master, gui.StatusEnabled, 90, 0, 10, 10, nil)
	st.down = g.NewWindowRaw(master, gui.StatusEnabled, 90, 50, 10, 10, nil)
	st.up.SetID(10043)
	st.down.SetID(10044)
	master.SetInputProc(st.handleGameListInput_438EF0)
	st.bindGameListScrollbar(master)
	for i := range st.columns {
		draw := gui.WindowData{Window: root, Style: gui.StyleScrollListBox}
		data := gui.ScrollListBoxData{Capacity: 10, LineHeight: 10}
		col := gui.NewScrollListBoxRaw(g, master, gui.StatusEnabled, i*15, 0, 15, 60, &draw, &data)
		col.SetID(uint(10038 + i))
		col.SetInputProc(st.handleGameListInput_438EF0)
		st.bindGameListScrollbar(col)
		for range 10 {
			gui.AddScrollListBoxLine(col, "row")
		}
		st.columns[i] = col
	}

	for _, step := range []struct {
		hit    *gui.Window
		event  input.MouseStateCode
		offset uint16
	}{
		{st.columns[0], input.NOX_MOUSE_WHEEL_DOWN, 23},
		{st.up, input.NOX_MOUSE_WHEEL_UP, 12},
		{st.columns[4], input.NOX_MOUSE_WHEEL_UP, 0},
	} {
		event := gui.AsWindowEvent(int(step.event), 0, 0)
		for win := step.hit; win != nil; win = win.Parent() {
			if gui.EventRespBool(win.DispatchInputEvent(event)) {
				break
			}
		}
		for i, col := range st.columns {
			data := (*gui.ScrollListBoxData)(col.WidgetData)
			if data.ScrollOffset != step.offset {
				t.Errorf("wheel %d over %d: column %d offset=%d, want %d", step.event, step.hit.ID(), i, data.ScrollOffset, step.offset)
			}
		}
		if st.selected != -1 {
			t.Fatal("the wheel selected a server")
		}
	}

	st.hostSelection = func() error { return nil }
	st.columns[0].DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_WHEEL_DOWN})
	for _, col := range st.columns {
		if got := (*gui.ScrollListBoxData)(col.WidgetData).ScrollOffset; got != 0 {
			t.Errorf("wheel moved column %d during host selection to %d", col.ID(), got)
		}
	}
}

func TestNoxWorldServerRowsMatchLegacyColumns(t *testing.T) {
	servers := []discover.Server{
		{
			Game: lobby.Game{
				Name:    "abcdefghijklmnop",
				Address: "192.0.2.1",
				Port:    18590,
				Mode:    lobby.ModeArena,
				Access:  lobby.AccessOpen,
				Players: lobby.PlayersInfo{Cur: 1, Max: 4},
			},
			Ping: 42*time.Millisecond + 900*time.Microsecond,
		},
		{
			Game: lobby.Game{
				Port:    18590,
				Mode:    lobby.ModeQuest,
				Access:  lobby.AccessPassword,
				Players: lobby.PlayersInfo{Cur: 4, Max: 4},
				Quest:   &lobby.QuestInfo{Stage: 7},
			},
			IP: netip.MustParseAddr("192.0.2.2"),
		},
		{
			// GAME.EXE rejects duplicate address/port pairs before insertion.
			Game: lobby.Game{
				Name:    "duplicate",
				Address: "192.0.2.1",
				Port:    18590,
			},
		},
		{
			// GAME.EXE also rejects entries that have no usable address.
			Game: lobby.Game{Name: "missing-address", Port: 18590},
		},
		{
			Game: lobby.Game{
				Name:    "closed",
				Address: "192.0.2.3",
				Port:    18590,
				Mode:    lobby.ModeElimination,
				Access:  lobby.AccessClosed,
				Players: lobby.PlayersInfo{Cur: 0, Max: 16},
			},
			NoPing: true,
		},
	}

	rows := noxWorldServerRows(servers, noxWorldTestLocalize)
	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if got, want := rows[0].name, "abcdefghijklmno"; got != want {
		t.Fatalf("name = %q, want %q", got, want)
	}
	if got, want := rows[0].players, "1/4"; got != want {
		t.Fatalf("players = %q, want %q", got, want)
	}
	if got, want := rows[0].mode, "[Arena]"; got != want {
		t.Fatalf("mode = %q, want %q", got, want)
	}
	if got, want := rows[0].ping, "42"; got != want {
		t.Fatalf("ping = %q, want %q", got, want)
	}
	if got, want := rows[0].status, "[Open]"; got != want {
		t.Fatalf("status = %q, want %q", got, want)
	}
	if got, want := rows[1].name, "192.0.2.2:18590"; got != want {
		t.Fatalf("fallback name = %q, want %q", got, want)
	}
	if got, want := rows[1].mode, "[Quest] 7"; got != want {
		t.Fatalf("quest mode = %q, want %q", got, want)
	}
	if got, want := rows[1].ping, "--"; got != want {
		t.Fatalf("unknown ping = %q, want %q", got, want)
	}
	if got, want := rows[1].status, "[Noxworld.wnd:private]"; got != want {
		t.Fatalf("private status = %q, want %q", got, want)
	}
	if got, want := rows[2].mode, "[Highlander]"; got != want {
		t.Fatalf("elimination mode = %q, want %q", got, want)
	}
	if got, want := rows[2].status, "[Noxworld.wnd:closed]"; got != want {
		t.Fatalf("closed status = %q, want %q", got, want)
	}
}

func TestNoxWorldServerRowsPreserveUTF8AndCapResults(t *testing.T) {
	if got, want := noxWorldTruncateServerName("12345678901234가"), "12345678901234"; got != want {
		t.Fatalf("UTF-8 truncation = %q, want %q", got, want)
	}

	servers := make([]discover.Server, noxWorldMaxServers+2)
	for i := range servers {
		servers[i].Name = "server"
		servers[i].Address = netip.AddrFrom4([4]byte{10, byte(i >> 16), byte(i >> 8), byte(i)}).String()
		servers[i].Port = 18590
	}
	if got := len(noxWorldServerRows(servers, noxWorldTestLocalize)); got != noxWorldMaxServers {
		t.Fatalf("row cap = %d, want %d", got, noxWorldMaxServers)
	}
}

func TestNoxWorldServerRowsUseTheJoinEndpoint(t *testing.T) {
	rooms := []discover.Server{
		{Game: lobby.Game{Address: "127.0.0.1:40000"}},
		{Game: lobby.Game{Address: " 127.0.0.1 ", Port: 40000, Name: "duplicate"}},
		{Game: lobby.Game{Address: "::ffff:127.0.0.1", Port: 40000, Name: "mapped duplicate"}},
		{
			Game: lobby.Game{Address: "[::ffff:127.0.0.1]:40001"},
			IP:   netip.MustParseAddr("::ffff:127.0.0.1"),
		},
		{Game: lobby.Game{Address: "2001:db8::1", Port: 40000, Name: "IPv6"}},
		{Game: lobby.Game{Address: "127.0.0.1", Port: 65536, Name: "out of range"}},
	}
	rows := noxWorldServerRows(rooms, noxWorldTestLocalize)
	if len(rows) != 2 {
		t.Fatalf("joinable, distinct rows = %d, want 2", len(rows))
	}
	for i, want := range []string{"127.0.0.1:40000", "127.0.0.1:40001"} {
		endpoint, err := noxWorldServerEndpoint(rows[i].server)
		if err != nil || endpoint.String() != want || rows[i].name != want {
			t.Errorf("row %d displays %q and joins %v (%v), want %q", i, rows[i].name, endpoint, err, want)
		}
	}
}

func TestNoxWorldSortButtonsMatchGAMEEXEToggles(t *testing.T) {
	sortMode := legacy.WOLServerSortMode_5AFB30()
	previous := *sortMode
	t.Cleanup(func() { *sortMode = previous })
	for _, tc := range []struct {
		button int
		base   int
	}{
		{10047, 0},
		{10048, 2},
		{10049, 4},
		{10050, 6},
		{10051, 8},
	} {
		*sortMode = ^uint32(0)
		if got := legacy.SelectWOLServerSortMode_4A0290(tc.button); got != tc.base {
			t.Errorf("button %d first sort = %d, want %d", tc.button, got, tc.base)
		}
		if got := legacy.SelectWOLServerSortMode_4A0290(tc.button); got != tc.base+1 {
			t.Errorf("button %d toggle sort = %d, want %d", tc.button, got, tc.base+1)
		}
		if got := legacy.SelectWOLServerSortMode_4A0290(tc.button); got != tc.base {
			t.Errorf("button %d second toggle = %d, want %d", tc.button, got, tc.base)
		}
	}
}

func TestNoxWorldSortRowsMatchLegacyKeys(t *testing.T) {
	base := noxWorldServerRows([]discover.Server{
		{
			Game: lobby.Game{Name: "charlie", Address: "127.0.0.1", Port: 18590, Players: lobby.PlayersInfo{Cur: 1}},
			Ping: 99 * time.Millisecond, FilterInfo: &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeArena), Status: 0x20},
		},
		{
			Game:       lobby.Game{Name: "Alpha", Address: "127.0.0.1", Port: 18591, Players: lobby.PlayersInfo{Cur: 3}},
			FilterInfo: &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeQuest)},
		},
		{
			Game: lobby.Game{Name: "bravo", Address: "127.0.0.1", Port: 18592, Players: lobby.PlayersInfo{Cur: 2}},
			Ping: 10 * time.Millisecond, FilterInfo: &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeCTF), Status: 0x10},
		},
	}, func(id string) string { return id })
	tests := []struct {
		sorting int
		want    []string
	}{
		{0, []string{"Alpha", "bravo", "charlie"}},
		{1, []string{"charlie", "bravo", "Alpha"}},
		{2, []string{"charlie", "bravo", "Alpha"}},
		{3, []string{"Alpha", "bravo", "charlie"}},
		{4, []string{"charlie", "bravo", "Alpha"}},
		{5, []string{"Alpha", "bravo", "charlie"}},
		{6, []string{"bravo", "charlie", "Alpha"}},
		{7, []string{"Alpha", "charlie", "bravo"}},
		{8, []string{"Alpha", "bravo", "charlie"}},
		{9, []string{"charlie", "bravo", "Alpha"}},
	}
	for _, tc := range tests {
		rows := append([]noxWorldServerRow(nil), base...)
		noxWorldSortRows(rows, tc.sorting)
		for i, want := range tc.want {
			if got := rows[i].name; got != want {
				t.Errorf("sorting %d row %d = %q, want %q", tc.sorting, i, got, want)
			}
		}
	}
}

func TestNoxWorldSortRowsReverseEqualKeysLikeLegacyInsertion(t *testing.T) {
	rows := []noxWorldServerRow{
		{name: "same", nameSortKey: "same", server: discover.Server{Game: lobby.Game{Address: "first"}}},
		{name: "SAME", nameSortKey: "same", server: discover.Server{Game: lobby.Game{Address: "second"}}},
		{name: "Same", nameSortKey: "same", server: discover.Server{Game: lobby.Game{Address: "third"}}},
	}
	noxWorldSortRows(rows, 0)
	for i, want := range []string{"third", "second", "first"} {
		if got := rows[i].server.Address; got != want {
			t.Fatalf("first sort row %d = %q, want %q", i, got, want)
		}
	}
	noxWorldSortRows(rows, 1)
	for i, want := range []string{"first", "second", "third"} {
		if got := rows[i].server.Address; got != want {
			t.Fatalf("second sort row %d = %q, want %q", i, got, want)
		}
	}
}

func TestNoxWorldSortRowsUsePackedCountsAndBaseModeLabels(t *testing.T) {
	rooms := []discover.Server{
		{
			Game:       lobby.Game{Name: "Écho", Address: "127.0.0.1", Port: 18590, Players: lobby.PlayersInfo{Cur: 300}},
			FilterInfo: &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeQuest), ScoreLimitOrQuestStage: 1},
		},
		{
			Game:       lobby.Game{Name: "écho", Address: "127.0.0.1", Port: 18591, Players: lobby.PlayersInfo{Cur: 255}},
			FilterInfo: &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeQuest), ScoreLimitOrQuestStage: 9},
		},
	}
	rows := noxWorldServerRows(rooms, func(id string) string { return id })
	noxWorldSortRows(rows, 0)
	if rows[0].name != "Écho" {
		t.Fatalf("the original C-locale name sort should put Écho first, got %q", rows[0].name)
	}
	noxWorldSortRows(rows, 3)
	if rows[0].name != "écho" || rows[0].players != "255/0" || rows[1].players != "255/0" {
		t.Fatalf("both advertised counts should tie at 255, got %q %q and %q %q",
			rows[0].name, rows[0].players, rows[1].name, rows[1].players)
	}
	rows = noxWorldServerRows(rooms, func(id string) string { return id })
	noxWorldSortRows(rows, 4)
	if rows[0].mode != "Quest 9" || rows[1].mode != "Quest 1" {
		t.Fatalf("Quest stage is displayed while both base labels tie, got %q and %q", rows[0].mode, rows[1].mode)
	}

	rooms[0].FilterInfo = &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeArena)}
	rooms[1].FilterInfo = &discover.ServerFilterInfo{Flags: uint16(noxflags.GameModeCTF)}
	rows = noxWorldServerRows(rooms, func(id string) string {
		if id == "Arena" {
			return "\uE000"
		}
		return "\U00010000"
	})
	noxWorldSortRows(rows, 4)
	if rows[0].mode != "\U00010000" {
		t.Fatalf("the mode sort should follow ordinal UTF-16, got %q first", rows[0].mode)
	}
}

func TestNoxWorldGameModeStringsMatchLegacyPriority(t *testing.T) {
	for mode, want := range map[lobby.GameMode]string{
		lobby.ModeQuest:       "[Quest]",
		lobby.ModeCTF:         "[CTF]",
		lobby.ModeElimination: "[Highlander]",
		lobby.ModeKOTR:        "[KotR]",
		lobby.ModeFlagBall:    "[Flagball]",
		lobby.ModeChat:        "[Chat]",
		lobby.ModeArena:       "[Arena]",
		lobby.ModeCoop:        "[Arena]",
		lobby.ModeCustom:      "[Arena]",
	} {
		room := discover.Server{Game: lobby.Game{Address: "192.0.2.1", Port: 18590, Mode: mode}}
		if got := noxWorldServerRows([]discover.Server{room}, noxWorldTestLocalize)[0].mode; got != want {
			t.Errorf("mode %q = %q, want %q", mode, got, want)
		}
	}
}

func TestNoxWorldServerEndpointRequiresLegacyIPv4AndValidPort(t *testing.T) {
	tests := []struct {
		name    string
		server  discover.Server
		want    string
		wantErr bool
	}{
		{
			name: "discovered IP wins",
			server: discover.Server{
				Game: lobby.Game{Address: "198.51.100.1", Port: 18590},
				IP:   netip.MustParseAddr("192.0.2.10"),
			},
			want: "192.0.2.10:18590",
		},
		{
			name:   "address and embedded port",
			server: discover.Server{Game: lobby.Game{Address: "192.0.2.20:19000"}},
			want:   "192.0.2.20:19000",
		},
		{
			name:   "standalone mapped IPv4",
			server: discover.Server{Game: lobby.Game{Address: "::ffff:192.0.2.20", Port: 40000}},
			want:   "192.0.2.20:40000",
		},
		{
			name:    "IPv6 unsupported by GAME.EXE record",
			server:  discover.Server{Game: lobby.Game{Address: "2001:db8::1", Port: 18590}},
			wantErr: true,
		},
		{
			name:    "invalid port",
			server:  discover.Server{Game: lobby.Game{Address: "192.0.2.30", Port: 65536}},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := noxWorldServerEndpoint(tc.server)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("endpoint = %s, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Fatalf("endpoint = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNoxWorldSelectedServerPreservesLegacyRecordOn64Bit(t *testing.T) {
	oldHost := clientGetServerHost()
	defer func() {
		noxWorldClearSelectedServer()
		clientSetServerHost(oldHost)
	}()
	srv := discover.Server{
		Game: lobby.Game{
			Name:    "0123456789abcdef",
			Address: "192.0.2.44",
			Port:    19044,
			Map:     "estate",
			Mode:    lobby.ModeQuest,
			Access:  lobby.AccessPassword,
			Players: lobby.PlayersInfo{Cur: 3, Max: 6},
			Quest:   &lobby.QuestInfo{Stage: 12},
		},
		Ping: 37 * time.Millisecond,
	}
	if err := noxWorldSetSelectedServer(srv); err != nil {
		t.Fatal(err)
	}
	if noxWorldSelected == nil {
		t.Fatal("selected record is nil")
	}
	if got, want := legacy.GetSelectedLobbyServer_69B3B4(), noxWorldSelected; got != want {
		t.Fatalf("legacy record pointer = %p, want %p", got, want)
	}
	if got, want := legacy.SelectedLobbyIPv4_43B300(), netip.MustParseAddr("192.0.2.44"); got != want {
		t.Fatalf("legacy address = %s, want %s", got, want)
	}
	if got, want := legacy.SelectedLobbyPort_43B320(), 19044; got != want {
		t.Fatalf("legacy port = %d, want %d", got, want)
	}
	if got, want := noxWorldSelected.ServerName(), "0123456789abcde"; got != want {
		t.Fatalf("server name = %q, want %q", got, want)
	}
	if got, want := noxWorldSelected.Flags(), noxflags.GameModeQuest; got != want {
		t.Fatalf("flags = %v, want %v", got, want)
	}
	if got, want := noxWorldSelected.QuestLevel(), 12; got != want {
		t.Fatalf("quest level = %d, want %d", got, want)
	}
	for _, field := range []struct {
		name      string
		got, want [2]byte
	}{
		{"port", noxWorldSelected.PortBytes, [2]byte{0x64, 0x4a}},
		{"game flags", noxWorldSelected.GameFlagBytes, [2]byte{0x00, 0x10}},
		{"Quest stage", noxWorldSelected.QuestStageBytes, [2]byte{0x0c, 0x00}},
	} {
		if field.got != field.want {
			t.Errorf("%s bytes = % x, want % x", field.name, field.got, field.want)
		}
	}
	if got, want := noxWorldSelected.Ping(), 37; got != want {
		t.Fatalf("ping = %d, want %d", got, want)
	}
	if got, want := clientGetServerHost(), "192.0.2.44"; got != want {
		t.Fatalf("client host = %q, want %q", got, want)
	}
	noxWorldClearSelectedServer()
	if selected := legacy.GetSelectedLobbyServer_69B3B4(); selected != nil {
		t.Fatalf("clearing the selection retained record %p", selected)
	}
}

func TestNoxWorldJoinSelectedRequiresSelectionAndUsesExactServer(t *testing.T) {
	srv := discover.Server{Game: lobby.Game{Name: "join-me", Address: "192.0.2.55", Port: 18590}}
	st := &noxWorldNativeState{
		rows:     []noxWorldServerRow{{server: srv}},
		selected: -1,
	}
	if err := st.joinSelected(); err == nil {
		t.Fatal("join without a selection succeeded")
	}
	var got discover.Server
	st.selected = 0
	st.onJoin = func(s discover.Server) error {
		got = s
		return nil
	}
	if err := st.joinSelected(); err != nil {
		t.Fatal(err)
	}
	if got.Name != srv.Name || got.Address != srv.Address || got.Port != srv.Port {
		t.Fatalf("join callback server = %+v, want %+v", got, srv)
	}
}

func TestNoxWorldHostButtonsChooseExactOriginalMode(t *testing.T) {
	base := noxflags.GameClient | noxflags.GameModeCTF | noxflags.GameNotQuest
	regular := noxWorldPlanHost(base, false)
	if regular.createOrJoin != 1 || regular.mapIndex != 0 || regular.quest || regular.showTubes || !regular.allowed || regular.mouse != image.Pt(408, 239) {
		t.Fatalf("regular host plan = %+v", regular)
	}
	if want := base | noxflags.GameOnline; regular.flags != want {
		t.Fatalf("regular flags = %v, want %v", regular.flags, want)
	}
	quest := noxWorldPlanHost(base, true)
	if quest.createOrJoin != 1 || quest.mapIndex != 0 || !quest.quest || !quest.showTubes || !quest.allowed || quest.mouse != image.Pt(408, 239) {
		t.Fatalf("quest host plan = %+v", quest)
	}
	if want := (base | noxflags.GameOnline) &^ noxflags.GameNotQuest; quest.flags != want {
		t.Fatalf("quest flags = %v, want %v", quest.flags, want)
	}
	disabled := noxWorldPlanHost(base|noxflags.GameWOLOfficialSession, false)
	if disabled.allowed {
		t.Fatalf("regular host must remain disabled for GAME.EXE flag 0x1000000: %+v", disabled)
	}
	if noxWorldRegularHostEnabled(base | noxflags.GameWOLOfficialSession) {
		t.Fatal("regular host button remained enabled for GAME.EXE flag 0x1000000")
	}
	if !noxWorldRegularHostEnabled(base) {
		t.Fatal("regular host button disabled without GAME.EXE flag 0x1000000")
	}

	var got []bool
	st := &noxWorldNativeState{onHost: func(quest bool) error {
		got = append(got, quest)
		return nil
	}}
	if err := st.host(false); err != nil {
		t.Fatal(err)
	}
	if err := st.host(true); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] || !got[1] {
		t.Fatalf("host callbacks = %v, want [false true]", got)
	}
}

func TestNoxWorldHostCursorPrecedesPlayerSelection(t *testing.T) {
	previousClient, previousBrowser := noxClient, noxWorldNative
	previousActive, previousRegion := legacy.LobbyHostSelectionActive_69B55C(), legacy.LobbySelectedRegion_59C574()
	t.Cleanup(func() {
		noxClient, noxWorldNative = previousClient, previousBrowser
		legacy.SetLobbyHostSelectionActive_69B55C(previousActive)
		legacy.SetLobbySelectedRegion_59C574(previousRegion)
	})
	screen := headless.New(image.Pt(640, 480))
	defer screen.Close()
	inp := input.New(slog.Default(), screen, false, 0)
	inp.SetWinSize(image.Rect(0, 0, 640, 480))
	inp.SetDrawWinSize(image.Pt(640, 480))
	noxClient = &Client{Client: &client.Client{Cursor: gui.CursorSelect, Inp: inp}}
	plan := noxWorldPlanHost(0, false)
	legacy.SetLobbyHostSelectionActive_69B55C(plan.createOrJoin)
	legacy.SetLobbySelectedRegion_59C574(plan.mapIndex)
	noxClient.ChangeMousePos(plan.mouse, true)
	selected := 0
	noxWorldNative = &noxWorldNativeState{
		hostCursorPending: true,
		hostSelection: func() error {
			selected++
			if noxClient.Cursor != gui.CursorSelect {
				t.Fatalf("player selection opened with cursor %v", noxClient.Cursor)
			}
			return nil
		},
	}

	noxWorldPoll()
	if noxClient.Cursor != gui.CursorCreateGame || selected != 0 {
		t.Fatal("the browser must stay open with the create-game cursor for one draw")
	}
	noxWorldPoll()
	noxWorldPoll()
	if selected != 1 {
		t.Fatalf("player selection opened %d times, want once", selected)
	}
	previousModal := activeModalDialog_69F0A4
	t.Cleanup(func() { activeModalDialog_69F0A4 = previousModal })
	activeModalDialog_69F0A4 = nil
	noxWorldNative.hostSelection = func() error {
		t.Fatal("selection before cursor draw")
		return nil
	}
	check := func(x, y int, want gui.Cursor) {
		t.Helper()
		noxWorldNative.hostCursorPending = true
		noxClient.Cursor = gui.CursorBusy
		noxClient.ChangeMousePos(image.Pt(x, y), true)
		noxWorldPoll()
		if noxClient.Cursor != want {
			t.Fatalf("region %d, (%d,%d): cursor %d, want %d", legacy.LobbySelectedRegion_59C574(), x, y, noxClient.Cursor, want)
		}
	}
	// game_exe_lobby_entry.py tests each side of the two open rectangles.
	for region, bounds := range map[int]image.Rectangle{
		0: image.Rect(226, 37, 590, 441), -1: image.Rect(216, 27, 600, 451),
	} {
		legacy.SetLobbySelectedRegion_59C574(region)
		check(408, 239, gui.CursorCreateGame)
		check(bounds.Min.X, 239, gui.CursorSelect)
		check(bounds.Min.X+1, 239, gui.CursorCreateGame)
		check(bounds.Max.X-1, 239, gui.CursorCreateGame)
		check(bounds.Max.X, 239, gui.CursorSelect)
		check(408, bounds.Min.Y, gui.CursorSelect)
		check(408, bounds.Min.Y+1, gui.CursorCreateGame)
		check(408, bounds.Max.Y-1, gui.CursorCreateGame)
		check(408, bounds.Max.Y, gui.CursorSelect)
	}
	activeModalDialog_69F0A4 = new(gui.Window)
	check(0, 0, gui.CursorBusy)
	check(408, 239, gui.CursorCreateGame)
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	check(408, 239, gui.CursorBusy)
	activeModalDialog_69F0A4 = nil
	check(408, 239, gui.CursorSelect)
}

func TestNoxWorldServerInfoDismissesBeyondPointerMargin(t *testing.T) {
	oldHost := clientGetServerHost()
	oldJoining := legacy.LobbyJoinPending_69B558()
	legacy.SetLobbyJoinPending_69B558(0)
	t.Cleanup(func() {
		noxWorldClearSelectedServer()
		clientSetServerHost(oldHost)
		legacy.SetLobbyJoinPending_69B558(oldJoining)
	})

	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if _, ok := ev.(gui.WindowFocus); ok {
			return gui.RawEventResp(1)
		}
		return nil
	})
	info := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 130, 120, nil)
	st := &noxWorldNativeState{root: root, info: info, selected: -1, rows: []noxWorldServerRow{{
		server: discover.Server{Game: lobby.Game{Name: "Local game", Address: "127.0.0.1", Port: 18590}},
	}}}
	st.list = gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 80, 60,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
		&gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
	st.list.SetID(10037)
	st.list.SetMessageProc(st.gameListMessage_439050)
	gui.AddScrollListBoxLine(st.list, " ")
	for i := range st.columns {
		st.columns[i] = gui.NewScrollListBoxRaw(g, st.list, gui.StatusEnabled, 0, 0, 80, 60,
			&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
			&gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
		gui.AddScrollListBoxLine(st.columns[i], "Local game")
	}
	selection := func(want int) {
		t.Helper()
		for _, col := range st.columns {
			if got := gui.EventRespInt(col.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0))); got != want {
				t.Fatalf("list selection = %d, want %d", got, want)
			}
		}
	}

	for _, tc := range []struct {
		edge    image.Point
		outside image.Point
	}{
		{image.Pt(-32, 45), image.Pt(-33, 45)},
		{image.Pt(162, 45), image.Pt(163, 45)},
		{image.Pt(65, -32), image.Pt(65, -33)},
		{image.Pt(65, 152), image.Pt(65, 153)},
	} {
		// Selecting the same row again must not stack a second copy of the popup.
		for range 2 {
			if err := st.selectGameListRow_4392B4(0, func() image.Point { return image.Pt(300, 40) }); err != nil {
				t.Fatal(err)
			}
		}
		origin := info.GlobalPos()
		if want := image.Pt(235, 55); origin != want {
			t.Fatalf("server details opened at %v, want original list-mode position %v", origin, want)
		}
		st.dismissInfoOutside(origin.Add(tc.edge))
		if info.GetFlags().IsHidden() || g.StackHead() != info || st.selected != 0 || noxWorldSelected == nil {
			t.Fatalf("popup closed on the inclusive boundary %v", tc.edge)
		}
		selection(0)

		legacy.SetLobbyJoinPending_69B558(1)
		st.dismissInfoOutside(origin.Add(tc.outside))
		legacy.SetLobbyJoinPending_69B558(0)
		if info.GetFlags().IsHidden() || noxWorldSelected == nil {
			t.Fatal("pointer motion cleared the server during Join")
		}
		st.dismissInfoOutside(origin.Add(tc.outside))
		if !info.GetFlags().IsHidden() || g.StackHead() != nil || g.Focused() != root {
			t.Fatalf("pointer exit %v did not close the popup and restore the browser", tc.outside)
		}
		if st.selected != -1 || noxWorldSelected != nil || len(st.rows) != 1 {
			t.Fatal("pointer exit must clear the selection and retain the server list")
		}
		selection(-1)
	}
}

func noxWorldTestDetailLines(srv discover.Server, online bool) []legacy.WOLServerDetailLine {
	record := noxWorldServerRecord(srv)
	if addr, err := noxWorldServerEndpoint(srv); err == nil {
		record.SetAddr(addr.Addr().String())
		record.SetPort(addr.Port())
	}
	return legacy.WOLServerDetailLines_4394D0(&record, noxWorldServerDetailText(srv, &record, online), noxWorldTestLocalize)
}

func TestNoxWorldServerInfoPopupMatchesLegacyCoreFields(t *testing.T) {
	room := discover.Server{
		Game: lobby.Game{
			Name:    "quest-server",
			Map:     "war01a",
			Mode:    lobby.ModeQuest,
			Quest:   &lobby.QuestInfo{Stage: 9},
			Players: lobby.PlayersInfo{Cur: 2, Max: 4},
		},
		Ping: 31 * time.Millisecond,
	}
	got := noxWorldTestDetailLines(room, false)
	want := []legacy.WOLServerDetailLine{
		{Text: "[Name]", Color: 14}, {Text: "quest-server", Color: -1}, {Color: -1},
		{Text: "[Ping]", Color: 14}, {Text: "31", Color: -1}, {Color: -1},
		{Text: "[GameType]", Color: 14}, {Text: "[Quest]", Color: -1}, {Color: -1},
		{Text: "[Stage]", Color: 14}, {Text: "9", Color: -1}, {Color: -1},
		{Text: "[Map]", Color: 14}, {Text: "war01a", Color: -1}, {Color: -1}, {Color: -1},
		{Text: "[Occupancy]", Color: 14}, {Text: "2/4", Color: -1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("info lines = %+v, want %+v", got, want)
	}
}

func TestNoxWorldServerInfoPositionMatchesLegacyBounds(t *testing.T) {
	for _, tc := range []struct {
		pos, want image.Point
		list      bool
	}{
		{image.Pt(0, 0), image.Pt(216, 27), false},
		{image.Pt(0, 0), image.Pt(216, 55), true},
		{image.Pt(400, 200), image.Pt(335, 180), true},
		{image.Pt(640, 480), image.Pt(470, 331), true},
	} {
		if got := legacy.WOLServerInfoPosition_439450(tc.pos, tc.list); got != tc.want {
			t.Errorf("popup from %v (list=%v) opens at %v, want %v", tc.pos, tc.list, got, tc.want)
		}
	}
}

func TestNoxWorldServerInfoShowsXWISHostBetweenNameAndPing(t *testing.T) {
	room := discover.Server{
		Source: "xwis", HostName: "Westwood",
		Game: lobby.Game{Name: "Friendly match"},
	}
	lines := noxWorldTestDetailLines(room, true)
	want := []legacy.WOLServerDetailLine{
		{Text: "[Name]", Color: 14}, {Text: "Friendly match", Color: -1}, {Color: -1},
		{Text: "[GameHost]", Color: 14}, {Text: "Westwood", Color: -1}, {Color: -1},
		{Text: "[Ping]", Color: 14}, {Text: "--", Color: -1},
	}
	if len(lines) < len(want) || !slices.Equal(lines[:len(want)], want) {
		t.Errorf("info lines = %+v, want prefix %+v", lines, want)
	}
}

func TestNoxWorldServerInfoShowsAddressForOnlineHostWithoutAccount(t *testing.T) {
	room := discover.Server{
		Source: "lobby",
		Game: lobby.Game{
			Name: "Friendly match", Address: "192.0.2.10", Port: 18590,
		},
	}
	lines := noxWorldTestDetailLines(room, true)
	want := []legacy.WOLServerDetailLine{
		{Text: "[Name]", Color: 14}, {Text: "Friendly match", Color: -1}, {Color: -1},
		{Text: "[GameHost]", Color: 14}, {Text: "192.0.2.10:18590", Color: -1}, {Color: -1},
		{Text: "[Ping]", Color: 14}, {Text: "--", Color: -1},
	}
	if len(lines) < len(want) || !slices.Equal(lines[:len(want)], want) {
		t.Errorf("info lines = %+v, want prefix %+v", lines, want)
	}
}

func TestNoxWorldServerInfoUsesAdvertisedSettings(t *testing.T) {
	const endpoint = "192.168.100.200"
	row := noxWorldServerRows([]discover.Server{{
		Game: lobby.Game{
			Address: endpoint, Port: 18590, Map: "estate", Mode: lobby.ModeArena,
			Res: lobby.Resolution{Width: 1920, Height: 1080}, Players: lobby.PlayersInfo{Cur: 3, Max: 8},
		},
		Ping:            9999 * time.Millisecond,
		ProtocolVersion: new(uint32),
		FilterInfo: &discover.ServerFilterInfo{
			Flags:   uint16(noxflags.GameOnline | noxflags.GameModeCTF | noxflags.GameModeKOTR | noxflags.GameFlag16),
			MapName: "WIZ01A", Resolution: 0x81,
		},
	}}, noxWorldTestLocalize)[0]
	if row.mode != "[CTF]" || row.ping != "--" {
		t.Errorf("room list showed mode %q and ping %q, want the advertised CTF mode and unknown ping", row.mode, row.ping)
	}
	got := noxWorldTestDetailLines(row.server, false)
	want := []legacy.WOLServerDetailLine{
		{Text: "[Name]", Color: 14}, {Text: endpoint + ":18590", Color: -1}, {Color: -1},
		{Text: "[Ping]", Color: 14}, {Text: "--", Color: -1}, {Color: -1},
		{Text: "[GameType]", Color: 14}, {Text: "[CTF]", Color: -1}, {Color: -1},
		{Text: "[Map]", Color: 14}, {Text: "WIZ01A", Color: -1}, {Color: -1},
		{Text: "[Clan]", Color: 6}, {Text: "[Ladder]", Color: 6}, {Color: -1},
		{Text: "[Occupancy]", Color: 14}, {Text: "3/8", Color: -1}, {Color: -1},
		{Text: "[Resolution]", Color: 14}, {Text: "800x600", Color: -1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("info lines = %+v, want %+v", got, want)
	}
}

func TestNoxWorldServerRowsUseAdvertisedQuestStageAndBothAccessFlags(t *testing.T) {
	for _, stage := range []uint16{0, 65535} {
		room := discover.Server{
			Game: lobby.Game{
				Address: "192.0.2.1", Port: 18590,
				Mode: lobby.ModeArena, Access: lobby.AccessOpen, Players: lobby.PlayersInfo{Cur: 2, Max: 10},
			},
			FilterInfo: &discover.ServerFilterInfo{
				Flags: uint16(noxflags.GameModeCTF | noxflags.GameModeQuest), Status: 0x35, ScoreLimitOrQuestStage: stage,
			},
		}
		row := noxWorldServerRows([]discover.Server{room}, noxWorldTestLocalize)[0]
		if want := fmt.Sprintf("[Quest] %d", stage); row.mode != want {
			t.Errorf("advertised stage %d: row mode = %q, want %q", stage, row.mode, want)
		}
		if row.status != "[Noxworld.wnd:private]+[Noxworld.wnd:closed]" || row.statusValue != 0x30 {
			t.Errorf("row status = %q (%#x), want private and closed", row.status, row.statusValue)
		}
		lines := noxWorldTestDetailLines(room, false)
		label := slices.Index(lines, legacy.WOLServerDetailLine{Text: "[Stage]", Color: 14})
		if label < 0 || lines[label+1].Text != fmt.Sprint(stage) {
			t.Errorf("advertised stage %d missing from popup %+v", stage, lines)
		}
	}
}
