package server

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestServerTeamsTeamFlagNativePointer(t *testing.T) {
	teams := serverTeams{Arr: make([]Team, 3)}
	team := &teams.Arr[1]
	flag := &Object{}

	teams.SetTeamFlag(team, flag)
	if got := teams.TeamFlag(team); got != flag {
		t.Fatalf("team flag = %p, want %p", got, flag)
	}
	teams.SetTeamFlag(team, nil)
	if got := teams.TeamFlag(team); got != nil {
		t.Fatalf("cleared team flag = %p, want nil", got)
	}
}

func TestServerTeamsResetClearsNativeTeamFlags(t *testing.T) {
	teams := serverTeams{Arr: make([]Team, 3)}
	team := &teams.Arr[1]
	teams.SetTeamFlag(team, &Object{})
	teams.Reset()
	if got := teams.TeamFlag(team); got != nil {
		t.Fatalf("reset team flag = %p, want nil", got)
	}
}

func TestTeamReset417C60ClearsSlotsAndCachesTranslatedTitles(t *testing.T) {
	sm := strman.New()
	srv := New(nil, nil, sm)
	t.Cleanup(srv.Close)
	teams := &srv.Teams
	teams.Reset()
	if teams.titlesLoaded_654D64 {
		t.Fatal("reset before loading game strings closed the title cache")
	}
	titleFile := filepath.Join(t.TempDir(), "team-titles.json")
	loadTitle := func(label string) {
		t.Helper()
		data := fmt.Sprintf(`{"lang":8,"entries":[{"id":"modifier.db:MaterialTeamRedDesc","vals":[{"str":%q}]}]}`, label)
		if err := os.WriteFile(titleFile, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := sm.ReadJSON(titleFile); err != nil {
			t.Fatal(err)
		}
	}
	loadTitle("Red")

	for i := range teams.Arr {
		teams.Arr[i] = Team{
			IDVal: TeamID(i + 1), Score: 40, active: 1, privateTeamID: 72, ChatSpawnFlag: &Object{},
		}
	}
	lastSlot := &teams.Arr[len(teams.Arr)-1]
	teams.SetTeamFlag(lastSlot, &Object{})
	teams.ActiveCnt = 9

	previousFlags := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(previousFlags)
	})
	noxflags.UnsetGamePlay(noxflags.GetGamePlay())
	noxflags.SetGamePlay(noxflags.GameplayTeamDamage | noxflags.GameplayUseTeams)
	srv.TeamsReset()

	if len(teams.Arr) != 17 {
		t.Fatalf("roster size = %d, want 17", len(teams.Arr))
	}
	for i, team := range teams.Arr {
		if team != (Team{}) {
			t.Errorf("team slot %d is still populated", i)
		}
	}
	if teams.TeamFlag(lastSlot) != nil || teams.Count() != 9 {
		t.Fatalf("flag or active count after reset = %p, %d", teams.TeamFlag(lastSlot), teams.Count())
	}
	if got := noxflags.GetGamePlay(); got != noxflags.GameplayAutoAssignTeams {
		t.Errorf("gameplay flags = %#x, want Auto-Assign only", got)
	}
	if got := teams.TeamTitle(TeamRed); got != "Red" {
		t.Fatalf("first translated title = %q, want Red", got)
	}

	loadTitle("빨강")
	teams.Reset()
	if got := teams.TeamTitle(TeamRed); got != "Red" {
		t.Errorf("session reset reloaded a cached team title: %q", got)
	}
	srv.RefreshLocalizedText()
	if got := teams.TeamTitle(TeamRed); got != "빨강" {
		t.Errorf("explicit localization refresh = %q, want 빨강", got)
	}
}
