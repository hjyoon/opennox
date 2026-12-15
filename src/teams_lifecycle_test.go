package opennox

import (
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamRemovalRetainsMapMembershipAndReusesSlot_418F20(t *testing.T) {
	for _, tc := range []struct {
		name      string
		removeAll bool
	}{
		{name: "single team"},
		{name: "all active teams", removeAll: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := server.New(nil, console.NewMultiPrinter(), strMan)
			s := &Server{Server: world}
			t.Cleanup(world.Close)
			oldServer, oldGame, oldTeamPlay := noxServer, noxflags.GetGame(), noxflags.HasGamePlay(noxflags.GameplayUseTeams)
			noxServer = s
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost)
			noxflags.SetGamePlay(noxflags.GameplayUseTeams)
			t.Cleanup(func() {
				noxServer = oldServer
				noxflags.ResetGame()
				noxflags.SetGame(oldGame)
				if !oldTeamPlay {
					noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
				} else {
					noxflags.SetGamePlay(noxflags.GameplayUseTeams)
				}
			})

			const teamID = 3
			team := s.Teams.Create(teamID)
			flag := &server.Object{NetCode: 452}
			unit := &server.Object{NetCode: 451, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive}
			s.Players.NewRaw(int(unit.NetCode))
			s.Objs.SetObjects(unit)
			t.Cleanup(func() { s.Objs.SetObjects(nil) })
			s.Teams.AttachObject(unit.TeamPtr(), teamID)
			s.Teams.AttachObject(flag.TeamPtr(), teamID)
			s.Teams.SetTeamFlag(team, flag)

			notified := 0
			s.Teams.OnCreateOrRemove(func() {
				if team.Active() {
					return // The same hook also sees the later replacement team.
				}
				notified++
				if s.Teams.Count() != 0 || s.Teams.FirstObjectTeam(team) != nil || s.Teams.TeamFlag(team) != nil {
					t.Fatal("roster callback observed a partially retired team")
				}
				if unit.TeamPtr().ID != 0 || flag.TeamPtr().ID != teamID {
					t.Fatalf("player and map object membership = %d, %d", unit.TeamPtr().ID, flag.TeamPtr().ID)
				}
			})
			if tc.removeAll {
				s.TeamsRemoveActive(false)
			} else {
				s.TeamRemove(team, false)
			}
			if notified != 1 || s.Teams.ByID(teamID) != nil || s.Teams.NextObjectTeam(flag.TeamPtr()) != nil {
				t.Fatal("team or member links survived removal")
			}
			if noxflags.HasGamePlay(noxflags.GameplayUseTeams) == tc.removeAll {
				t.Fatal("unexpected Use Teams setting after removal")
			}

			replacement := s.Teams.Create(teamID)
			if replacement != team || s.Teams.MemberCount(replacement) != 0 || s.Teams.FirstObjectTeam(replacement) != nil {
				t.Fatal("reused team slot has old members")
			}
			s.Teams.AttachObject(flag.TeamPtr(), teamID)
			if s.Teams.FirstObjectTeam(replacement) != flag.TeamPtr() || s.Teams.MemberCount(replacement) != 1 {
				t.Fatal("retired ownership prevented the map object from attaching again")
			}
		})
	}
}
