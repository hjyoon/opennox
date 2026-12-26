package opennox

import (
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamAutoAssignBalancesPlayersInsteadOfObjectiveObjects(t *testing.T) {
	legacy.InitBlobData()
	for _, test := range []struct {
		name        string
		objectives  [2]int
		memberships [2]int
		want        server.TeamID
	}{
		{"flags do not break the tie", [2]int{1, 0}, [2]int{0, 0}, 1},
		{"fewer players wins despite more flags", [2]int{2, 0}, [2]int{0, 2}, 1},
		{"the second team has fewer players", [2]int{0, 2}, [2]int{1, 0}, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			verifyTeamAutoAssignPlayerCounts(t, test.objectives, test.memberships, test.want)
		})
	}
}

func verifyTeamAutoAssignPlayerCounts(t *testing.T, objectives, memberships [2]int, want server.TeamID) {
	t.Helper()
	world := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	previous := noxServer
	noxServer = &Server{Server: world}
	t.Cleanup(func() { noxServer = previous })
	world.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeCTF
	defer noxflags.BindGameFlagState(&world.GameFlags, &world.ServerRuleWords().Dirty_5D5360)()

	for teamIndex, count := range objectives {
		teamID := server.TeamID(teamIndex + 1)
		if world.Teams.GetOrCreate(teamID) == nil {
			t.Fatalf("could not create team %d", teamID)
		}
		for range count {
			flag := &server.Object{ObjClass: object.ClassFlag, ObjNext: world.Objs.First()}
			world.Objs.SetObjects(flag)
			world.Teams.AttachObject(&flag.TeamVal, teamID)
		}
	}
	addPlayer := func(index ntype.PlayerInd, teamID server.TeamID) *server.Object {
		code := uint32(40 + index)
		unit := &server.Object{ObjClass: object.ClassPlayer, NetCode: code, ObjNext: world.Objs.First()}
		world.Objs.SetObjects(unit)
		player := world.Players.ResetInd(index)
		player.Active, player.NetCodeVal, player.PlayerUnit = 1, code, unit
		if teamID != 0 {
			world.Teams.AttachObject(&unit.TeamVal, teamID)
		}
		return unit
	}
	for index, teamID := range memberships {
		if teamID != 0 {
			addPlayer(ntype.PlayerInd(index), server.TeamID(teamID))
		}
	}
	newPlayer := addPlayer(2, 0)
	legacy.TeamAutoAssignInWorld_4181F0(world, false)
	if newPlayer.TeamVal.ID != want {
		t.Fatalf("team with flags %v and player teams %v = %d, want %d",
			objectives, memberships, newPlayer.TeamVal.ID, want)
	}
}
