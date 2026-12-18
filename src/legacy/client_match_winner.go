package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func scoreLimitForRoundResult(host bool) int32 {
	if host {
		flags := int16(noxflags.GetGame())
		return int32(uint16(gameModeScoreLimit_40A020(flags)))
	}
	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(0))
	return int32(settings.ScoreLimit)
}

func adjustPlayerRoundResultCounters(player *server.Player, isWinner, elimination bool, scoreLimit int32) {
	if player == nil || player.StatusFlags&server.PlayerStatusObserver != 0 {
		return
	}
	if elimination {
		// The PE32 death count at Player +0x85C is compared as a signed DWORD
		// at 00494847, 0049486E, 0049499B and 00494A1E.
		deathCount := int32(player.DeathCount)
		if isWinner {
			if deathCount >= scoreLimit {
				player.DeathCount = uint32(scoreLimit - 1)
			}
		} else if deathCount < scoreLimit {
			player.DeathCount = uint32(scoreLimit)
		}
		return
	}
	if isWinner {
		player.Score = scoreLimit
	} else if player.Score >= scoreLimit {
		player.Score = scoreLimit - 1
	}
}

// adjustPlayerStandingsForWinner_4947E0 adjusts the displayed
// winning and losing player counters against the round's score limit.
// GAME.EXE PE32 file offset 0x947E0.
func adjustPlayerStandingsForWinner_4947E0(winningPlayer *server.Player) {
	scoreLimit := scoreLimitForRoundResult(noxflags.HasGame(noxflags.GameHost))
	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		adjustPlayerRoundResultCounters(player, player == winningPlayer, elimination, scoreLimit)
	}
}

// adjustTeamStandingsForWinner_4948B0 updates the team scores and
// adjusts opposing players using the server unit list or client drawable list.
// GAME.EXE PE32 file offset 0x948B0.
func adjustTeamStandingsForWinner_4948B0(winningTeam *server.Team) {
	if winningTeam == nil {
		return
	}
	host := noxflags.HasGame(noxflags.GameHost)
	scoreLimit := scoreLimitForRoundResult(host)
	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	world := GetServer().S()
	if !elimination {
		for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
			if team == winningTeam {
				team.Score = scoreLimit
			} else if team.Score >= scoreLimit {
				team.Score = scoreLimit - 1
			}
		}
	}
	winningTeamID := winningTeam.ID()
	adjustOpposingPlayer := func(membership *server.ObjectTeam, playerNetCode uint32) {
		if !world.Teams.ContainsObject(membership, winningTeamID) {
			player := lookupPlayerByNetCode417040(playerNetCode)
			adjustPlayerRoundResultCounters(player, false, elimination, scoreLimit)
		}
	}
	if host {
		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			adjustOpposingPlayer(&unit.TeamVal, unit.NetCode)
		}
	} else {
		for drawable := GetClient().Cli().Objs.FirstPlayerDrawable_45A000(); drawable != nil; drawable = drawable.NextPlayerDrawable_45A010() {
			adjustOpposingPlayer(&drawable.TeamVal, drawable.NetCode32)
		}
	}
}
