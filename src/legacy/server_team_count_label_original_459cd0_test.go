package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerTeamCountLabelOriginal459CD0(t *testing.T) {
	// GAME.EXE ran both team count paths, localization, formatting and
	// child lookup with observed team enumeration and window messages.
	type message struct{ Window, Text string }
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		TeamIDs       []uint32
		Cases         []struct {
			Name, SwapOn          string
			Closed, MissingFormat bool
			Active                int
			Flags                 noxflags.GameFlag
			RecordFlags           uint16
			Result                int32
			Messages              []message
			Consumers             []string
		}
	}
	raw, err := os.ReadFile("testdata/server_team_count_label_original_459cd0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 || len(fixture.TeamIDs) == 0 {
		t.Fatal("missing original team count label fixtures")
	}
	rootBefore, flagsBefore := serverWindows.options, noxflags.GetGame()
	t.Cleanup(func() {
		serverWindows.options = rootBefore
		noxflags.ResetGame()
		noxflags.SetGame(flagsBefore)
	})
	teams := make([]server.Team, len(fixture.TeamIDs))
	for i, id := range fixture.TeamIDs {
		teams[i].SetPrivateTeamID(id)
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			if tc.MissingFormat {
				delete(catalog, "guiserv.c:NumTeamsMsg")
			}
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			world.Teams.ActiveCnt = tc.Active
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			var region [320]byte
			t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
				World: world, Region: unsafe.Pointer(&region[0]),
			}))
			settings := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(0))
			settings.GameFlags = tc.RecordFlags
			var consumers []string
			teamIndex := 0
			t.Cleanup(pushTeamEntriesRuntime417CF0(&teamEntriesRuntime417CF0{
				FirstTeam: func() *server.Team {
					consumers = append(consumers, "registered")
					teamIndex = 0
					return &teams[0]
				},
				NextTeam: func(*server.Team) *server.Team {
					teamIndex++
					if teamIndex == len(teams) {
						return nil
					}
					return &teams[teamIndex]
				},
			}))

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			roots := make(map[string]*gui.Window)
			var messages []message
			for _, role := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
				roots[role] = root
				label := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if ev.EventCode() != gui.EventStaticTextSetText {
						return nil
					}
					word, value := ev.EventArgsC()
					if uint32(value) != 0xffffffff {
						t.Errorf("team count text value = %#x, want 0xffffffff", value)
					}
					messages = append(messages, message{role, alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))})
					return gui.RawEventResp(0x76543210)
				})
				label.SetID(10110)
			}
			serverWindows.options = roots["a"]
			if tc.Closed {
				serverWindows.options = nil
			}
			readServer := GetServer
			lookups := 0
			GetServer = func() Server {
				lookups++
				if (tc.SwapOn == "count" && lookups == 1) || (tc.SwapOn == "lookup" && lookups == 2) {
					serverWindows.options = roots["b"]
				}
				return readServer()
			}
			if result := updateServerTeamCountLabel_459CD0(); result != tc.Result {
				t.Errorf("team count label returned %#x, want %#x", result, tc.Result)
			}
			if lookups == 2 {
				consumers = append(consumers, "active")
			}
			if !slices.Equal(consumers, tc.Consumers) {
				t.Errorf("count sources = %v, want %v", consumers, tc.Consumers)
			}
			if !slices.Equal(messages, tc.Messages) {
				t.Errorf("team count messages = %+v, want %+v", messages, tc.Messages)
			}
		})
	}
}
