package server

import noxflags "github.com/opennox/opennox/v1/common/flags"

type teamHighScoreWinnerHooks5099B0[T comparable] struct {
	firstTeam      func() T
	nextTeam       func(T) T
	loadTeamScore  func(T) int32
	setGameFlags   func(uint32)
	hasGameFlags   func(uint32) bool
	sendFlagBall   func(T) int32
	sendFlagWinner func(T, uint8) int32
}

// GAME.EXE 005099B0 (PE32 file offset 0x1099B0) compares signed team scores.
// Team Lessons are
// signed dwords, -1 is the initial threshold, equal leaders produce a nil
// winner, and the mode test occurs only after game flag 8 is set.
func teamHighScoreWinner5099B0[T comparable](hooks teamHighScoreWinnerHooks5099B0[T]) int32 {
	best := int32(-1)
	var candidate T
	tied := false

	var nilTeam T
	for team := hooks.firstTeam(); team != nilTeam; team = hooks.nextTeam(team) {
		score := hooks.loadTeamScore(team)
		if score >= best {
			tied = score == best && candidate != nilTeam
			best = hooks.loadTeamScore(team)
			candidate = team
		}
	}

	hooks.setGameFlags(uint32(noxflags.GameRoundEnded))
	if tied {
		candidate = nilTeam
	}
	if hooks.hasGameFlags(uint32(noxflags.GameModeFlagBall)) {
		return hooks.sendFlagBall(candidate)
	}
	return hooks.sendFlagWinner(candidate, MatchWinnerByTimeLimit)
}
