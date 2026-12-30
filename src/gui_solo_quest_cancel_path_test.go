package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSoloQuestCancellationEntryPath(t *testing.T) {
	type soundRequest struct {
		Sound  sound.ID
		Volume int
		Menu   gui.StateID
		Phase  gui.AnimState
		Host   int
	}
	type backActivation struct {
		Menu          gui.StateID
		Host          int
		BrowserHidden bool
	}
	type browserState struct {
		Menu          gui.StateID
		Phase         gui.AnimState
		Host          int
		Position      int
		JoinPending   int `json:"ready"`
		BrowserHidden bool
		InfoHidden    bool
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name               string
			Request            uint32
			Host               int
			Picker             gui.StateID
			Suspended          bool
			Entering, Resuming []soundRequest
			Backs              []backActivation
			Browser            browserState
		}
	}
	data, err := os.ReadFile("testdata/solo_quest_cancel_original_4382ce.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Solo Quest cancellation cases")
	}
	logger := slog.Default()
	s := server.New(logger, nil, strman.New())
	t.Cleanup(s.Close)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, 4, 60)
			g := st.root.GUI()
			back := g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 25, 25, nil)
			back.SetID(10010)
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 40, 20, nil)
			previousPhase, previousSpeed := gui.AnimGlobalState(), gui.AnimSpeed
			gui.AnimSpeed = 1
			st.anim = gui.NewAnim(st.root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			t.Cleanup(st.anim.Free)

			previousClient, previousServer := noxClient, noxServer
			noxServer = &Server{Server: s}
			noxClient = &Client{Client: &client.Client{Log: logger, Server: s, GUI: g}}
			for _, id := range []gui.StateID{client.StateMainMenu, connectionState4AA270, client.StateServerList} {
				noxClient.GameAddStateCode(id)
			}
			previousRoot, previousInfo := legacy.LobbyBrowserWindow_69B518(), legacy.LobbyServerInfoWindow_69B52C()
			legacy.BindLobbyBrowser_69B518(st.root, st.info)
			previousHost, previousJoinPending := legacy.LobbyHostSelectionActive_69B55C(), legacy.LobbyJoinPending_69B558()
			legacy.SetLobbyHostSelectionActive_69B55C(tc.Host)
			previousRequest := memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C)
			previousQuest := memmap.Uint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
			previousJoinQuest := memmap.Uint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458)
			setSoloQuestMenuRequest_4D6F90(tc.Request)
			noxServer.setQuestModeSelection_4D6F60(1)
			legacy.SetQuestJoinSelection_4D6F80(1)
			previousSound := legacy.ClientPlaySoundSpecial
			t.Cleanup(func() {
				legacy.ClientPlaySoundSpecial = previousSound
				legacy.SetLobbyHostSelectionActive_69B55C(previousHost)
				legacy.SetLobbyJoinPending_69B558(previousJoinPending)
				setSoloQuestMenuRequest_4D6F90(previousRequest)
				*memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454) = previousQuest
				legacy.SetQuestJoinSelection_4D6F80(int(previousJoinQuest))
				legacy.BindLobbyBrowser_69B518(previousRoot, previousInfo)
				noxClient, noxServer = previousClient, previousServer
				gui.SetAnimGlobalState(previousPhase)
				gui.AnimSpeed = previousSpeed
			})

			var sounds []soundRequest
			var backs []backActivation
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				menu, host := noxClient.GameGetStateCode(), legacy.LobbyHostSelectionActive_69B55C()
				sounds = append(sounds, soundRequest{id, volume, menu, gui.AnimGlobalState(), host})
				if id == sound.SoundButtonPress {
					backs = append(backs, backActivation{menu, host, st.root.Flags.IsHidden()})
				}
			}
			st.suspendForPlayerSelection_43B460()
			noxClient.GameAddStateCode(tc.Picker)
			gui.AnimTick()
			if hidden := st.root.Flags.IsHidden() && st.info.Flags.IsHidden(); hidden != tc.Suspended {
				t.Fatalf("picker retained a visible browser: %t", !hidden)
			}
			if !slices.Equal(sounds, tc.Entering) {
				t.Fatalf("picker entry sounds %+v, want %+v", sounds, tc.Entering)
			}

			sounds = nil
			noxClient.GamePopState()
			legacy.SetLobbyJoinPending_69B558(1)
			if showServerBrowser_4379F0() != 1 {
				t.Fatal("could not resume the existing browser")
			}
			if !slices.Equal(sounds, tc.Resuming) || !slices.Equal(backs, tc.Backs) {
				t.Errorf("resume sounds %+v and Back activations %+v, want %+v and %+v", sounds, backs, tc.Resuming, tc.Backs)
			}
			if noxWorldNative != st || legacy.LobbyBrowserWindow_69B518() != st.root || st.generation != 0 {
				t.Error("return replaced the retained browser or started discovery")
			}

			wantState := tc.Browser
			if tc.Request == 0 {
				// The native list view keeps its details popup closed on an ordinary return.
				wantState.InfoHidden = true
			}
			gotState := browserState{
				noxClient.GameGetStateCode(), gui.AnimGlobalState(), legacy.LobbyHostSelectionActive_69B55C(),
				st.root.Offs().Y, legacy.LobbyJoinPending_69B558(), st.root.Flags.IsHidden(), st.info.Flags.IsHidden(),
			}
			if gotState != wantState {
				t.Errorf("resumed browser %+v, want %+v", gotState, wantState)
			}
			if mode, join := memmap.Uint32(0x5D4594, legacy.QuestModeSelectionOffset_750454),
				memmap.Uint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458); mode != 0 || join != 0 {
				t.Errorf("Quest mode words after resuming = %d, %d", mode, join)
			}
		})
	}
}
