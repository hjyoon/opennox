package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type noxWorldOriginalSortRoom struct {
	Name                        string
	Port, Players, Ping, Access int
}

func (room noxWorldOriginalSortRoom) server() discover.Server {
	return discover.Server{
		Game: lobby.Game{
			Name: room.Name, Address: "192.0.2.5", Port: room.Port,
			Players: lobby.PlayersInfo{Cur: room.Players, Max: 8},
		},
		Ping: time.Duration(room.Ping) * time.Millisecond,
		FilterInfo: &discover.ServerFilterInfo{
			Status: byte(room.Access), Flags: uint16(noxflags.GameModeArena),
		},
	}
}

func TestNoxWorldWestwoodResults43ACC0(t *testing.T) {
	oldClient, oldServer, oldLobby := noxClient, noxServer, winWestwoodLobby
	mode, filter := legacy.ServerBrowserFilter_48A020(1)
	oldSort, joining := *legacy.WOLServerSortMode_5AFB30(), legacy.LobbyJoinPending_69B558()
	t.Cleanup(func() {
		noxClient, noxServer, winWestwoodLobby = oldClient, oldServer, oldLobby
		legacy.StoreServerBrowserFilter_489FF0(1, mode, filter)
		*legacy.WOLServerSortMode_5AFB30() = oldSort
		legacy.SetLobbyJoinPending_69B558(joining)
	})
	log := slog.Default()
	srv := server.New(log, nil, strman.New())
	t.Cleanup(srv.Close)
	noxServer = &Server{Server: srv}
	winWestwoodLobby = &westwoodLobbyScreen{profile: westwoodProfile{Name: "Bob"}}
	legacy.StoreServerBrowserFilter_489FF0(1, 2, legacy.WOLServerFilter{CheckLatency: 1, MaxLatency: 50})
	room := func(port, ping int, channel string) discover.Server {
		r := noxWorldOriginalSortRoom{Name: "Bob's_game", Port: port, Ping: ping}.server()
		r.HostName, r.WestwoodChannel = "Bob", channel
		return r
	}
	for _, tc := range []struct {
		sort  uint32
		ports []int
		pings []string
	}{
		{6, []int{18592, 18593, 18594}, []string{"27", "41", "--"}},
		{7, []int{18594, 18593, 18592}, []string{"--", "41", "27"}},
	} {
		st := newNoxWorldScrollbarTestState(t, 12, 50)
		noxClient = &Client{Client: &client.Client{Log: log, Server: srv, GUI: st.root.GUI()}}
		st.online = true
		*legacy.WOLServerSortMode_5AFB30() = tc.sort
		late := noxWorldDiscoveryResult{servers: []discover.Server{room(18599, 10, "#Ix")}}
		legacy.SetLobbyJoinPending_69B558(1)
		st.applyDiscoveryResult(late)
		if len(st.rows) != 0 {
			t.Fatalf("published %d rooms during join", len(st.rows))
		}
		legacy.SetLobbyJoinPending_69B558(0)
		st.applyDiscoveryResult(noxWorldDiscoveryResult{servers: []discover.Server{
			room(18590, 11, "Bob's_game"), room(18591, 12, "#Bob's_game"),
			room(18593, 41, "#Bob's_game2"), room(18594, 0, ""),
			room(18592, 27, "#bob's_game"), room(18592, 13, "#duplicate"),
			room(18595, 51, "#slow"),
		}})
		st.applyDiscoveryResult(late)
		var ports []int
		var pings []string
		column := (*gui.ScrollListBoxData)(st.columns[3].WidgetData)
		for i, row := range st.rows {
			ports = append(ports, row.server.Port)
			pings = append(pings, alloc.GoString16S(column.AllocatedRows()[i].Text[:]))
		}
		if !slices.Equal(ports, tc.ports) || !slices.Equal(pings, tc.pings) {
			t.Errorf("sort %d: ports %v, ping column %v, want %v, %v", tc.sort, ports, pings, tc.ports, tc.pings)
		}
	}
}

func TestNoxWorldSortControlsMatchOriginal43A4D4(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Viewport      int
		Rooms         []noxWorldOriginalSortRoom
		Cases         []struct {
			Name                            string
			Control                         uint
			InitialSort, Sort, SelectedPort int
			Response                        int
			Arrivals, Shown                 []int
			Initial                         [3]int
			Cleared                         [6][3]int
			ClearWindows                    []uint
			PopupVisible                    bool
		}
	}
	data, err := os.ReadFile("testdata/nox_world_sort_controls_original_43a4d4.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 12 {
		t.Fatal("missing original Nox World sort button cases")
	}
	rooms := make(map[int]discover.Server, len(fixture.Rooms))
	for _, room := range fixture.Rooms {
		rooms[room.Port] = room.server()
	}
	oldSound, oldHost := legacy.ClientPlaySoundSpecial, noxServerHost
	sortMode := legacy.WOLServerSortMode_5AFB30()
	savedSortMode := *sortMode
	t.Cleanup(func() {
		legacy.ClientPlaySoundSpecial, noxServerHost = oldSound, oldHost
		*sortMode = savedSortMode
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, len(fixture.Rooms)+1, fixture.Viewport)
			g := st.root.GUI()
			t.Cleanup(noxWorldClearSelectedServer)
			popupPos := image.Pt(35, 45)
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, popupPos.X, popupPos.Y, 70, 80, nil)
			st.infoList = gui.NewScrollListBoxRaw(g, st.info, gui.StatusEnabled, 0, 0, 60, 70,
				&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
			servers := make([]discover.Server, 0, len(tc.Arrivals))
			for _, port := range tc.Arrivals {
				servers = append(servers, rooms[port])
			}
			st.rows = noxWorldServerRows(servers, func(id string) string { return id })
			*sortMode = uint32(tc.InitialSort)
			st.renderRows()
			if tc.PopupVisible {
				st.selected = tc.Initial[1]
				if err := noxWorldSetSelectedServer(st.rows[st.selected].server); err != nil {
					t.Fatal(err)
				}
				st.info.ShowModal()
				st.info.StackPush()
				gui.AddScrollListBoxLine(st.infoList, "Original selected room details")
			}
			previousRecord := noxWorldSelected
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			var cleared [6][3]int
			var clearWindows []uint
			var sounds []sound.ID
			legacy.ClientPlaySoundSpecial = func(id sound.ID, _ int) { sounds = append(sounds, id) }
			for i, list := range lists {
				gui.ScrollListBoxProcPre(list, gui.AsWindowEvent(gui.EventListSetSelection, uintptr(uint32(tc.Initial[1])), 0))
				listData := (*gui.ScrollListBoxData)(list.WidgetData)
				listData.ScrollOffset = uint16(tc.Initial[2])
				list.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					var result gui.WindowEventResp
					if i == 0 {
						result = st.gameListMessage_439050(win, event)
					} else {
						result = gui.ScrollListBoxProcPre(win, event)
					}
					if event.EventCode() == gui.EventListClear {
						clearWindows = append(clearWindows, win.ID())
						cleared[i] = [3]int{int(listData.ItemCount), gui.ScrollListBoxSelection(win), int(listData.ScrollOffset)}
						if int(*sortMode) != tc.InitialSort || !slices.Equal(sounds, []sound.ID{sound.SoundButtonPress}) {
							t.Error("list must clear after the sound and before changing the sort order")
						}
					}
					return result
				})
			}
			control := g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 20, 10, nil)
			control.SetID(tc.Control)
			response := gui.EventRespInt(st.root.DispatchWindowMessage(&WindowControlActivated{Control: control}))
			if int(*sortMode) != tc.Sort || response != tc.Response {
				t.Errorf("sort and response are %d, %d; want %d, %d", *sortMode, response, tc.Sort, tc.Response)
			}
			if !slices.Equal(clearWindows, tc.ClearWindows) || cleared != tc.Cleared {
				t.Errorf("list clear sequence %v and states %v; want %v and %v", clearWindows, cleared, tc.ClearWindows, tc.Cleared)
			}
			for i, list := range lists {
				listData := (*gui.ScrollListBoxData)(list.WidgetData)
				if got := [3]int{int(listData.ItemCount), gui.ScrollListBoxSelection(list), int(listData.ScrollOffset)}; got != [3]int{len(tc.Shown), -1, 0} {
					t.Errorf("rebuilt list %d has count, selection and scroll %v", i, got)
				}
			}
			var ports []int
			names := (*gui.ScrollListBoxData)(st.columns[0].WidgetData)
			for i, row := range st.rows {
				ports = append(ports, row.server.Port)
				if name := alloc.GoString16S(names.AllocatedRows()[i].Text[:]); name != row.name {
					t.Errorf("displayed name in row %d is %q, want %q", i, name, row.name)
				}
			}
			if !slices.Equal(ports, tc.Shown) {
				t.Errorf("server order by port %v, want %v", ports, tc.Shown)
			}
			if open := !st.info.GetFlags().IsHidden(); open != tc.PopupVisible || noxWorldSelected != previousRecord ||
				legacy.SelectedLobbyPort_43B320() != tc.SelectedPort || st.info.GlobalPos() != popupPos {
				t.Errorf("sorting changed the popup or selected server, visible %t and port %d", open, legacy.SelectedLobbyPort_43B320())
			}
			if tc.PopupVisible {
				details := (*gui.ScrollListBoxData)(st.infoList.WidgetData)
				if details.ItemCount != 1 || g.StackHead() != st.info {
					t.Errorf("sorting left %d detail rows and popup stacked: %t", details.ItemCount, g.StackHead() == st.info)
				}
				st.onJoin = func(server discover.Server) error {
					if server.Port != tc.SelectedPort {
						t.Errorf("joining port %d, want original port %d", server.Port, tc.SelectedPort)
					}
					return nil
				}
				if err := st.joinSelected(); err != nil {
					t.Errorf("selected room is unavailable after sorting: %v", err)
				}
			}
		})
	}
}

func TestNoxWorldSortPersistsAcrossBrowsersLikeOriginal43A9D0(t *testing.T) {
	const child = "OPENNOX_TEST_NOX_WORLD_SORT_LIFECYCLE"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNoxWorldSortPersistsAcrossBrowsersLikeOriginal43A9D0$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Nox World sort lifecycle comparison failed: %v\n%s", err, output)
		}
		return
	}
	var fixture struct {
		GameExeSHA256 string
		Rooms         []noxWorldOriginalSortRoom
		Cases         []struct {
			Name                                      string
			ConnectionMode                            int
			Control                                   uint
			InitialSort, SelectedSort, SortAfterClose int
			InitialOrder, SelectedOrder               []int
		}
	}
	data, err := os.ReadFile("testdata/nox_world_sort_lifecycle_original_43a9d0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 3 {
		t.Fatal("missing original Nox World sort lifecycle cases")
	}

	log := slog.Default()
	srv := server.New(log, nil, strman.New())
	t.Cleanup(srv.Close)
	noxServer = &Server{Server: srv}
	checkMode := func(t *testing.T, want int) {
		t.Helper()
		if got := int(*legacy.WOLServerSortMode_5AFB30()); got != want {
			t.Errorf("sort mode %d, want %d", got, want)
		}
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, len(fixture.Rooms)+1, 30)
			g := st.root.GUI()
			noxClient = &Client{Client: &client.Client{Log: log, Server: srv, GUI: g}}
			st.online = tc.ConnectionMode == 1
			legacy.SetConnectionMode_43AF50(tc.ConnectionMode)
			legacy.StoreServerBrowserFilter_489FF0(int32(tc.ConnectionMode), 0, legacy.WOLServerFilter{})
			rooms := make([]discover.Server, 0, len(fixture.Rooms))
			for _, room := range fixture.Rooms {
				rooms = append(rooms, room.server())
			}
			checkOrder := func(want []int) {
				t.Helper()
				var ports []int
				for _, row := range st.rows {
					ports = append(ports, row.server.Port)
				}
				if !slices.Equal(ports, want) {
					t.Errorf("server order by port %v, want %v", ports, want)
				}
			}
			st.applyDiscoveryResult(noxWorldDiscoveryResult{servers: rooms})
			checkMode(t, tc.InitialSort)
			checkOrder(tc.InitialOrder)
			header := g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 20, 10, nil)
			header.SetID(tc.Control)
			st.root.DispatchWindowMessage(&WindowControlActivated{Control: header})
			checkMode(t, tc.SelectedSort)
			checkOrder(tc.SelectedOrder)
			closeNoxWorldNativeState()
			checkMode(t, tc.SortAfterClose)
		})
	}
}
