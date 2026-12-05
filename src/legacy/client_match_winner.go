package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func matchScoreLimit(host bool) int32 {
	if host {
		flags := int16(noxflags.GetGame())
		return int32(uint16(gameModeScoreLimit_40A020(flags)))
	}
	settings := (*server.Settings2)(gameSettingsRecordPointer_416590(0))
	return int32(settings.ScoreLimit)
}

func applyMatchScore(player *server.Player, winner, elimination bool, limit int32) {
	if player == nil || player.StatusFlags&1 != 0 {
		return
	}
	if elimination {
		if winner {
			if player.DeathCount >= uint32(limit) {
				player.DeathCount = uint32(limit - 1)
			}
		} else if player.DeathCount < uint32(limit) {
			player.DeathCount = uint32(limit)
		}
		return
	}
	if winner {
		player.Lessons = limit
	} else if player.Lessons >= limit {
		player.Lessons = limit - 1
	}
}

func applyPlayerMatchWinner(winner *server.Player) {
	limit := matchScoreLimit(noxflags.HasGame(noxflags.GameHost))
	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		applyMatchScore(player, player == winner, elimination, limit)
	}
}

func applyTeamMatchWinner(winner *server.Team) {
	if winner == nil {
		return
	}
	host := noxflags.HasGame(noxflags.GameHost)
	limit := matchScoreLimit(host)
	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	world := GetServer().S()
	if !elimination {
		for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
			if team == winner {
				team.Lessons = limit
			} else if team.Lessons >= limit {
				team.Lessons = limit - 1
			}
		}
	}
	winnerID := winner.ID()
	report := func(team *server.ObjectTeam, code uint32) {
		if !world.Teams.ContainsObject(team, winnerID) {
			player := lookupPlayerByNetCode417040(code)
			applyMatchScore(player, false, elimination, limit)
		}
	}
	if host {
		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			report(&unit.TeamVal, unit.NetCode)
		}
	} else {
		for dr := GetClient().Cli().Objs.FirstPlayerDrawable_45A000(); dr != nil; dr = dr.NextPlayerDrawable_45A010() {
			report(&dr.TeamVal, dr.NetCode32)
		}
	}
}
