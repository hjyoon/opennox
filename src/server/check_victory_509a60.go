package server

const (
	checkVictoryCompleteFlag509A60    = uint32(0x08)
	checkVictoryCoopTeamFlag509A60    = uint32(0x200)
	checkVictoryEliminationFlag509A60 = uint32(0x400)
	checkVictoryObserverFlag509A60    = uint32(0x01)
	checkVictoryWinnerArg509A60       = uint8(0x00)
)

// checkVictoryHooks509A60 exposes the live field reads and service calls made
// by GAME.EXE 00509A60. In particular, update data and Player are loaded before
// the observer/score tests, and score fields are not read for observers.
type checkVictoryHooks509A60[T comparable, O comparable, U, P any] struct {
	hasGameFlag       func(uint32) bool
	loadGameFlags     func() uint16
	loadScoreLimit    func(uint16) uint16
	firstTeam         func() T
	nextTeam          func(T) T
	loadTeamScore     func(T) int32
	firstPlayer       func() O
	nextPlayer        func(O) O
	loadUpdate        func(O) U
	loadPlayer        func(U) P
	loadPlayerFlags   func(P) uint32
	loadPlayerScore   func(P) int32
	loadPlayerDeaths  func(P) uint32
	hasTeam           func(O) bool
	loadObjectTeamID  func(O) uint8
	teamByID          func(uint8) T
	gameplayHasRivals func() bool
	setGameFlags      func(uint32)
	sendTeamWinner    func(T, uint8) int32
	sendPlayerWinner  func(O, uint8) int32
}

// checkVictory509A60 selects the original mode-specific victory routine.
func checkVictory509A60[T comparable, O comparable, U, P any](
	hooks checkVictoryHooks509A60[T, O, U, P],
) {
	if hooks.hasGameFlag(checkVictoryEliminationFlag509A60) {
		checkEliminationVictory_509B40(hooks)
		return
	}
	checkScoreLimitVictory_509A80(hooks)
}

// checkEliminationVictory_509B40 checks the remaining team or player below the death limit.
func checkEliminationVictory_509B40[T comparable, O comparable, U, P any](
	hooks checkVictoryHooks509A60[T, O, U, P],
) {
	var nilTeam T
	var nilObject O

	limit := int32(hooks.loadScoreLimit(hooks.loadGameFlags()))
	if limit == 0 {
		return
	}

	var teamCandidate T
	var playerCandidate O
	for unit := hooks.firstPlayer(); unit != nilObject; unit = hooks.nextPlayer(unit) {
		update := hooks.loadUpdate(unit)
		player := hooks.loadPlayer(update)
		// GAME.EXE 00509B8E uses JGE on the signed death count.
		if hooks.loadPlayerFlags(player)&checkVictoryObserverFlag509A60 != 0 ||
			int32(hooks.loadPlayerDeaths(player)) >= limit {
			continue
		}
		if hooks.hasTeam(unit) {
			team := hooks.teamByID(hooks.loadObjectTeamID(unit))
			if teamCandidate != nilTeam {
				if teamCandidate != team {
					return
				}
			} else {
				teamCandidate = team
			}
			continue
		}
		if playerCandidate != nilObject || teamCandidate != nilTeam {
			return
		}
		playerCandidate = unit
	}

	if !hooks.gameplayHasRivals() {
		return
	}
	hooks.setGameFlags(checkVictoryCompleteFlag509A60)
	if teamCandidate != nilTeam {
		hooks.sendTeamWinner(teamCandidate, checkVictoryWinnerArg509A60)
	} else {
		hooks.sendPlayerWinner(playerCandidate, checkVictoryWinnerArg509A60)
	}
}

// checkScoreLimitVictory_509A80 gives teams precedence when checking the score limit.
func checkScoreLimitVictory_509A80[T comparable, O comparable, U, P any](
	hooks checkVictoryHooks509A60[T, O, U, P],
) {
	var nilTeam T
	var nilObject O

	if hooks.hasGameFlag(checkVictoryCoopTeamFlag509A60) {
		return
	}
	limit := int32(hooks.loadScoreLimit(hooks.loadGameFlags()))
	if limit == 0 {
		return
	}

	for team := hooks.firstTeam(); team != nilTeam; team = hooks.nextTeam(team) {
		if hooks.loadTeamScore(team) >= limit {
			hooks.setGameFlags(checkVictoryCompleteFlag509A60)
			hooks.sendTeamWinner(team, checkVictoryWinnerArg509A60)
			return
		}
	}
	for unit := hooks.firstPlayer(); unit != nilObject; unit = hooks.nextPlayer(unit) {
		update := hooks.loadUpdate(unit)
		player := hooks.loadPlayer(update)
		if hooks.loadPlayerFlags(player)&checkVictoryObserverFlag509A60 == 0 &&
			hooks.loadPlayerScore(player) >= limit {
			hooks.setGameFlags(checkVictoryCompleteFlag509A60)
			hooks.sendPlayerWinner(unit, checkVictoryWinnerArg509A60)
			return
		}
	}
}
