package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchRosterRequiresLinkedTeamMembers(t *testing.T) {
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })

	newMatch := func() (*Server, *server.Player, *server.Team) {
		match := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
		t.Cleanup(match.Server.Close)
		match.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
		red, blue := match.Teams.GetOrCreate(2), match.Teams.GetOrCreate(3)
		addPlayer := func(slot ntype.PlayerInd, teamID server.TeamID) *server.Player {
			player := match.Players.ResetInd(slot)
			player.Active, player.PlayerInd = 1, byte(slot)
			player.PlayerUnit = &server.Object{
				ObjClass:   object.ClassPlayer,
				UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player}),
			}
			player.PlayerUnit.TeamVal.ID = teamID
			return player
		}
		redPlayer := addPlayer(7, red.ID())
		match.Teams.AttachObject(redPlayer.PlayerUnit.TeamPtr(), red.ID())
		return match, addPlayer(server.HostPlayerIndex, blue.ID()), blue
	}
	active, activeBlue, activeTeam := newMatch()
	other, otherBlue, otherTeam := newMatch()
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	if got := legacy.Nox_xxx_countNonEliminatedPlayersInTeam_40A830(activeTeam); got != 0 {
		t.Errorf("active unlinked player count = %d, want zero", got)
	}
	if legacy.HasMatchOpponents_40A8A0() != 0 || legacy.HasMatchOpponentsInWorld_40A8A0(other.Server) != 0 {
		t.Error("a team ID alone qualified as an opponent")
	}

	active.Teams.AttachObject(activeBlue.PlayerUnit.TeamPtr(), activeTeam.ID())
	if legacy.HasMatchOpponents_40A8A0() != 1 || legacy.HasMatchOpponentsInWorld_40A8A0(other.Server) != 0 {
		t.Error("active membership affected the other match")
	}
	if count := legacy.CountNonEliminatedPlayersInTeamInWorld_40A830(other.Server, otherTeam); count != 0 {
		t.Errorf("other match's unlinked count = %d, want zero", count)
	}
	other.Teams.AttachObject(otherBlue.PlayerUnit.TeamPtr(), otherTeam.ID())
	if count := legacy.CountNonEliminatedPlayersInTeamInWorld_40A830(other.Server, otherTeam); count != 1 {
		t.Errorf("other match's linked count = %d, want one", count)
	}
	noxflags.SetEngine(noxflags.EngineNoRendering)
	if count := legacy.Nox_xxx_countNonEliminatedPlayersInTeam_40A830(activeTeam); count != 0 {
		t.Errorf("dedicated host survivor count = %d, want zero", count)
	}
	if count := legacy.CountNonEliminatedPlayersInTeamInWorld_40A830(other.Server, otherTeam); count != 0 {
		t.Errorf("other match's dedicated host survivor count = %d, want zero", count)
	}
	otherBlue.StatusFlags = server.PlayerStatusObserver
	if legacy.HasMatchOpponentsInWorld_40A8A0(other.Server) != 0 {
		t.Error("an ordinary observer qualified as an opponent")
	}
	otherBlue.StatusFlags |= server.PlayerStatusEliminated
	if legacy.HasMatchOpponentsInWorld_40A8A0(other.Server) != 1 {
		t.Error("an eliminated observer was omitted from the opponents check")
	}
}
