package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldRetainedInfoMatchesOriginal43823C(t *testing.T) {
	type popupState struct {
		Hidden      bool
		Port        int
		Stacked     bool
		JoinPending int
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name            string
			Origin, Pointer [2]int
			OriginalPort    int
			Resumed, Drawn  popupState
		}
	}
	data, err := os.ReadFile("testdata/nox_world_retained_info_original_43823c.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original retained popup cases")
	}
	logger := slog.Default()
	s := server.New(logger, nil, strman.New())
	t.Cleanup(s.Close)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, 4, 60)
			g := st.root.GUI()
			st.root.Flags |= gui.StatusAbove
			st.list.Hide()
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusAbove|gui.StatusHidden,
				tc.Origin[0], tc.Origin[1], 130, 120, nil)
			st.anim = gui.NewAnim(st.root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			st.anim.SetState(gui.AnimOutDone)
			t.Cleanup(st.anim.Free)
			st.root.Hide()

			oldClient, oldServer := noxClient, noxServer
			oldRoot, oldInfo := legacy.LobbyBrowserWindow_69B518(), legacy.LobbyServerInfoWindow_69B52C()
			oldPending, oldJoinState := legacy.LobbyJoinPending_69B558(), legacy.ClientJoinState_43AF80()
			oldRequest := memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C)
			oldQuest := memmap.Uint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
			oldJoinMode := memmap.Uint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458)
			oldHosting, oldHost := legacy.LobbyHostSelectionActive_69B55C(), clientGetServerHost()
			oldPhase := gui.AnimGlobalState()
			t.Cleanup(func() {
				noxWorldClearSelectedServer()
				clientSetServerHost(oldHost)
				noxClient, noxServer = oldClient, oldServer
				legacy.BindLobbyBrowser_69B518(oldRoot, oldInfo)
				legacy.SetLobbyJoinPending_69B558(oldPending)
				legacy.SetClientJoinState_43AF90(oldJoinState)
				legacy.SetLobbyHostSelectionActive_69B55C(oldHosting)
				setSoloQuestMenuRequest_4D6F90(oldRequest)
				*memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454) = oldQuest
				legacy.SetQuestJoinSelection_4D6F80(int(oldJoinMode))
				gui.SetAnimGlobalState(oldPhase)
			})
			inp := input.New(logger, &consoleEntryTestInput{}, false, 0)
			inp.SetMouseBounds(image.Rect(0, 0, 640, 480))
			inp.ChangeMousePos(image.Pt(tc.Pointer[0], tc.Pointer[1]), true)
			noxServer = &Server{Server: s}
			noxClient = &Client{Client: &client.Client{Log: logger, Server: s, GUI: g, Inp: inp}}
			noxClient.GameAddStateCode(client.StateServerList)
			legacy.BindLobbyBrowser_69B518(st.root, st.info)
			legacy.SetLobbyJoinPending_69B558(1)
			setSoloQuestMenuRequest_4D6F90(0)
			if tc.OriginalPort != 0 {
				room := discover.Server{Game: lobby.Game{Address: "127.0.0.1", Port: tc.OriginalPort}}
				st.rows = []noxWorldServerRow{{server: room}}
				st.selected = 0
				if err := noxWorldSetSelectedServer(room); err != nil {
					t.Fatal(err)
				}
			}

			originalRecord := noxWorldSelected
			var drawn []string
			st.root.SetDraw(func(*gui.Window, *gui.WindowData) int {
				drawn = append(drawn, "browser")
				st.dismissInfoOutside(noxClient.GetMousePos())
				return 1
			})
			st.info.SetDraw(func(*gui.Window, *gui.WindowData) int {
				drawn = append(drawn, "info")
				return 1
			})
			snapshot := func() popupState {
				return popupState{st.info.Flags.IsHidden(), legacy.SelectedLobbyPort_43B320(),
					g.StackHead() == st.info, legacy.LobbyJoinPending_69B558()}
			}
			if showServerBrowser_4379F0() != 1 {
				t.Fatal("retained browser did not reopen")
			}
			wantResumed, wantDrawn := tc.Resumed, tc.Drawn
			if tc.OriginalPort == 0 {
				// Keep the details hidden when there is no room to show.
				wantResumed.Hidden, wantDrawn.Hidden = true, true
			}
			if got := snapshot(); got != wantResumed {
				t.Errorf("resumed popup %+v, want %+v", got, wantResumed)
			}
			if tc.OriginalPort != 0 && noxWorldSelected != originalRecord {
				t.Error("the prior room record was replaced on return")
			}
			g.Draw()
			if got := snapshot(); got != wantDrawn {
				t.Errorf("popup after pointer check %+v, want %+v", got, wantDrawn)
			}
			wantOrder := []string{"browser"}
			if !wantDrawn.Hidden {
				wantOrder = append(wantOrder, "info")
			}
			if !slices.Equal(drawn, wantOrder) {
				t.Errorf("draw order %v, want %v", drawn, wantOrder)
			}
			st.onJoin = func(room discover.Server) error {
				if room.Port != wantDrawn.Port {
					t.Errorf("Join targeted port %d, want %d", room.Port, wantDrawn.Port)
				}
				return nil
			}
			if err := st.joinSelected(); (err == nil) != (wantDrawn.Port != 0) {
				t.Errorf("Join availability = %v with selected port %d", err, wantDrawn.Port)
			}
		})
	}
}
