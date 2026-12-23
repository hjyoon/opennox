package legacy

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

type serverOptionUseTeamsProbe struct {
	Server
	removeActive func(bool)
}

func (s serverOptionUseTeamsProbe) TeamsRemoveActive(notify bool) int {
	s.removeActive(notify)
	return 0
}

func TestServerOptionUseTeamsOriginal458C3E(t *testing.T) {
	// GAME.EXE ran the button callback and widget updates with observers
	// for the team operations. A team callback can replace the panel.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, ReplaceAt      string
			Gameplay, FlagsAfter noxflags.GameplayFlag
			TeamsAfter           int
			SetAutoOnCreate      bool
			After                map[string][5]bool
			Result               int32
		}
	}
	raw, err := os.ReadFile("testdata/server_option_use_teams_original_458c3e.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Use Teams cases")
	}

	oldPanel, oldSound := serverOptionChildren.teamSettingsPanel_6D3D80, ClientPlaySoundSpecial
	oldGameplay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		serverOptionChildren.teamSettingsPanel_6D3D80, ClientPlaySoundSpecial = oldPanel, oldSound
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldGameplay)
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(tc.Gameplay)
			teamsWereActive := noxflags.HasGamePlay(noxflags.GameplayUseTeams)
			world := useLocalizedVariantTestCatalog(t, strman.New())
			world.Printer = console.NewMultiPrinter()
			if teamsWereActive {
				world.Teams.Create(0)
				world.Teams.Create(0)
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			panels := make(map[string]*gui.Window)
			controls := make(map[string][5]*gui.Window)
			for _, role := range []string{"a", "b"} {
				panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverOptionEventCallback)
				panel.SetID(serverOptionTeamPanelID)
				panels[role] = panel
				var children [5]*gui.Window
				for i := range children {
					child := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, nil)
					child.SetID(uint(10330 + i))
					child.SetEnabled(teamsWereActive)
					children[i] = child
				}
				controls[role] = children
			}
			serverOptionChildren.teamSettingsPanel_6D3D80 = panels["a"]

			sounds := 0
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				sounds++
				if id != 766 || volume != 100 {
					t.Errorf("activation sound = %d at %d, want 766 at 100", id, volume)
				}
			}
			onTeamChange := func(action string) {
				if sounds != 1 {
					t.Errorf("team %s ran after %d activation sounds, want 1", action, sounds)
				}
				for role, children := range controls {
					for _, child := range children {
						if child.Flags.IsEnabled() != teamsWereActive {
							t.Errorf("panel %s changed control %d during team %s", role, child.ID(), action)
						}
					}
				}
				if tc.ReplaceAt == action {
					serverOptionChildren.teamSettingsPanel_6D3D80 = panels["b"]
				}
			}
			world.Teams.OnCreateOrRemove(func() {
				onTeamChange("create")
				if tc.SetAutoOnCreate {
					noxflags.SetGamePlay(noxflags.GameplayAutoAssignTeams)
				}
			})
			probe := serverOptionUseTeamsProbe{
				Server: GetServer(),
				removeActive: func(notify bool) {
					if !notify {
						t.Error("Use Teams did not request removal notification")
					}
					noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
					for team := world.Teams.First(); team != nil; team = world.Teams.First() {
						world.Teams.RetireTeam_418FD4(team)
					}
					onTeamChange("remove")
				},
			}
			GetServer = func() Server { return probe }

			event := gui.AsWindowPointerEvent(gui.EventControlActivated, controls["a"][0].C(), 0)
			if result := int32(panels["a"].DispatchWindowMessage(event).EventRespC()); result != tc.Result {
				t.Errorf("activation returned %d, want %d", result, tc.Result)
			}
			for role, children := range controls {
				var enabled [5]bool
				for i, child := range children {
					enabled[i] = child.Flags.IsEnabled()
				}
				if want := tc.After[role]; enabled != want {
					t.Errorf("enabled controls on panel %s = %v, want %v", role, enabled, want)
				}
			}
			if flags, teams := noxflags.GetGamePlay(), world.Teams.Count(); flags != tc.FlagsAfter || teams != tc.TeamsAfter {
				t.Errorf("gameplay flags and team count = %#x, %d, want %#x, %d", flags, teams, tc.FlagsAfter, tc.TeamsAfter)
			}
		})
	}
}
