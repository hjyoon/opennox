package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
)

func TestNoxWorldInfoDismissMatchesOriginal438C80(t *testing.T) {
	type selectionCommand struct {
		Hidden, Stacked bool
		Port            int
	}
	var fixture struct {
		GameExeSHA256             string
		X, Y, Width, Height, Port int
		Cases                     []struct {
			Name                                    string
			DX, DY                                  int
			Joining, InitiallyHidden, RootFocusable bool
			Commands                                []selectionCommand
			Final                                   struct {
				Hidden, Stacked, Focused, RecordRetained bool
				Port                                     int
			}
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_info_dismiss_original_438c80.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World info dismissal cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, 4, 60)
			g := st.root.GUI()
			if !tc.RootFocusable {
				st.root.Flags |= gui.StatusNoFocus
			}
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled, fixture.X, fixture.Y, fixture.Width, fixture.Height, nil)
			st.infoList = gui.NewScrollListBoxRaw(g, st.info, gui.StatusEnabled, 0, 0, 100, 90,
				&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
			gui.AddScrollListBoxLine(st.infoList, "Room details")
			if tc.InitiallyHidden {
				st.info.Hide()
			} else if st.info.StackPush() != 0 {
				t.Fatal("could not stack the server info popup")
			}
			previousFocus := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if ev.EventCode() == gui.EventWindowFocus {
					return gui.RawEventResp(1)
				}
				return nil
			})
			previousFocus.Focus()
			previousHost, oldJoining := clientGetServerHost(), legacy.LobbyJoinPending_69B558()
			legacy.SetLobbyJoinPending_69B558(bool2int(tc.Joining))
			t.Cleanup(func() {
				noxWorldClearSelectedServer()
				clientSetServerHost(previousHost)
				legacy.SetLobbyJoinPending_69B558(oldJoining)
			})
			if err := noxWorldSetSelectedServer(discover.Server{Game: lobby.Game{Address: "127.0.0.1", Port: fixture.Port}}); err != nil {
				t.Fatal(err)
			}
			st.selected = 0
			if tc.InitiallyHidden {
				legacy.SetLobbyServerInfoOpen_69B564(0)
			}

			var got []selectionCommand
			st.list.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if ev.EventCode() == gui.EventListSetSelection {
					row, extra := ev.EventArgsC()
					if uint32(row) != ^uint32(0) || extra != 0 {
						t.Errorf("selection command carried %#x, %#x", row, extra)
					}
					got = append(got, selectionCommand{st.info.Flags.IsHidden(), g.StackHead() == st.info, legacy.SelectedLobbyPort_43B320()})
				}
				return st.gameListMessage_439050(win, ev)
			})
			st.dismissInfoOutside(image.Pt(fixture.X+tc.DX, fixture.Y+tc.DY))
			if !slices.Equal(got, tc.Commands) {
				t.Errorf("master selection commands %+v, want %+v", got, tc.Commands)
			}
			if st.info.Flags.IsHidden() != tc.Final.Hidden || (g.StackHead() == st.info) != tc.Final.Stacked ||
				(g.Focused() == st.root) != tc.Final.Focused || legacy.SelectedLobbyPort_43B320() != tc.Final.Port {
				t.Errorf("dismissal state differs from the original %+v", tc.Final)
			}
			// The original retains a borrowed row pointer. OpenNox releases its owned copy on dismissal.
			dismissed := len(tc.Commands) != 0
			if (noxWorldSelected != nil) != (tc.Final.RecordRetained && !dismissed) || (st.selected < 0) != dismissed {
				t.Error("the Go selection lifetime does not match the dismissal")
			}
			if data := (*gui.ScrollListBoxData)(st.infoList.WidgetData); data.ItemCount != 1 {
				t.Errorf("info list contains %d rows after dismissal, want 1", data.ItemCount)
			}
		})
	}
}
