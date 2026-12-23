package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestNoxWorldSortControlsMatchOriginal43A4D4(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Viewport      int
		Rooms         []struct {
			Name                        string
			Port, Players, Ping, Access int
		}
		Cases []struct {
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
		rooms[room.Port] = discover.Server{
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
	oldSound, oldHost := legacy.ClientPlaySoundSpecial, noxServerHost
	t.Cleanup(func() {
		legacy.ClientPlaySoundSpecial, noxServerHost = oldSound, oldHost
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
			st.sorting = tc.InitialSort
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
						if st.sorting != tc.InitialSort || !slices.Equal(sounds, []sound.ID{sound.SoundButtonPress}) {
							t.Error("list must clear after the sound and before changing the sort order")
						}
					}
					return result
				})
			}
			control := g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 20, 10, nil)
			control.SetID(tc.Control)
			response := gui.EventRespInt(st.root.DispatchWindowMessage(&WindowControlActivated{Control: control}))
			if st.sorting != tc.Sort || response != tc.Response {
				t.Errorf("sort and response are %d, %d; want %d, %d", st.sorting, response, tc.Sort, tc.Response)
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
