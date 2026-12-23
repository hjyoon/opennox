package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
)

func TestNoxWorldColumnSelectionMatchesOriginal439295(t *testing.T) {
	var fixture struct {
		GameExeSHA256   string
		Viewport, Count int
		Cases           []struct {
			Name          string
			Sender        uint
			InputRow      uint32
			FinalRow      int
			InitialPos    [2]int
			MoveMouse     bool
			ShrinkResults bool
			Selected      [6]int
			PopupOpen     bool
			Opened        []struct {
				Row   int
				Point [2]int
			}
			Phases   []string
			Response int
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_select_original_439295.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World row selection cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, fixture.Count+1, fixture.Viewport)
			g := st.root.GUI()
			const firstPort = 18590
			st.rows = make([]noxWorldServerRow, fixture.Count)
			for i := range st.rows {
				st.rows[i].server = discover.Server{Game: lobby.Game{Address: "127.0.0.1", Port: firstPort + i}}
			}
			oldHost := clientGetServerHost()
			oldClient := noxClient
			t.Cleanup(func() {
				noxWorldClearSelectedServer()
				clientSetServerHost(oldHost)
				noxClient = oldClient
			})
			inp := input.New(slog.Default(), &consoleEntryTestInput{}, false, 0)
			inp.SetMouseBounds(image.Rect(0, 0, 640, 480))
			inp.ChangeMousePos(image.Pt(tc.InitialPos[0], tc.InitialPos[1]), true)
			noxClient = &Client{Client: &client.Client{Inp: inp, GUI: g, Log: slog.Default()}}
			const oldRow = 1
			if err := noxWorldSetSelectedServer(st.rows[oldRow].server); err != nil {
				t.Fatal(err)
			}
			st.selected = oldRow
			oldPosition := image.Pt(55, 55)
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, oldPosition.X, oldPosition.Y, 130, 120, nil)
			st.info.ShowModal()
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			for _, win := range lists {
				for range fixture.Count {
					gui.AddScrollListBoxLine(win, " ")
				}
				gui.ScrollListBoxProcPre(win, gui.AsWindowEvent(gui.EventListSetSelection, 3, 0))
			}
			var notifications []string
			for _, col := range st.columns {
				col.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == gui.EventListSetSelection {
						notifications = append(notifications, fmt.Sprintf("column %d", win.ID()))
						if noxWorldSelected == nil || noxWorldSelected.Port() != firstPort+oldRow {
							t.Error("selected record changed before the columns were notified")
						}
						if len(notifications) == len(st.columns) {
							if tc.MoveMouse {
								inp.ChangeMousePos(image.Pt(415, 133), true)
							}
							if tc.ShrinkResults {
								st.rows = st.rows[:2]
							}
						}
					}
					return gui.ScrollListBoxProcPre(win, event)
				})
			}
			sender := st.list.ChildByID(tc.Sender)
			destination := sender.DrawData().Window
			if sender == st.list {
				destination = st.list
			}
			if destination != st.list {
				t.Fatalf("column %d reports selection to window %d", sender.ID(), destination.ID())
			}
			response := gui.EventRespInt(destination.DispatchWindowMessage(&WindowListSelection{List: sender, RowIndex: uintptr(tc.InputRow)}))
			var columnPhases []string
			for _, phase := range tc.Phases {
				if strings.HasPrefix(phase, "column ") {
					columnPhases = append(columnPhases, phase)
				}
			}
			wantSelected := tc.Selected
			wantRow, wantPort := tc.FinalRow, firstPort+tc.FinalRow
			wantOpen := tc.PopupOpen
			if tc.ShrinkResults || uint64(tc.InputRow) >= uint64(fixture.Count) {
				// A stale or empty row closes the OpenNox popup and clears all six selections.
				columnPhases = append(columnPhases, columnPhases...)
				wantRow, wantPort, wantOpen = -1, 0, false
				wantSelected = [6]int{-1, -1, -1, -1, -1, -1}
			}
			if !slices.Equal(notifications, columnPhases) || response != tc.Response {
				t.Errorf("column notifications %v with response %d, want %v with response %d", notifications, response, columnPhases, tc.Response)
			}
			var selected [6]int
			for i, win := range lists {
				selected[i] = gui.ScrollListBoxSelection(win)
			}
			if selected != wantSelected {
				t.Errorf("list selections %v, want %v", selected, wantSelected)
			}
			if port := legacy.SelectedLobbyPort_43B320(); st.selected != wantRow || port != wantPort {
				t.Errorf("selected row %d with port %d, want row %d with port %d", st.selected, port, wantRow, wantPort)
			}
			if open := !st.info.GetFlags().IsHidden(); open != wantOpen {
				t.Errorf("popup open is %t, want %t", open, wantOpen)
			}
			if !wantOpen && noxWorldSelected != nil {
				t.Error("closed popup still has a join target")
			}
			wantPosition := oldPosition
			if len(tc.Opened) != 0 {
				point := tc.Opened[0].Point
				wantPosition = legacy.WOLServerInfoPosition_439450(image.Pt(point[0], point[1]), true)
			}
			if got := st.info.GlobalPos(); got != wantPosition {
				t.Errorf("popup position %v, want %v", got, wantPosition)
			}
		})
	}
}
