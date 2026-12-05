package server

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	flagPickupBallGameBallName4EA800       = "GameBall"
	flagPickupBallStartName4EA800          = "GameBallStart"
	flagPickupBallPlayerClass4EA800        = uint8(object.ClassPlayer)
	flagBallGoalDestroyedCarrierFlag4EA800 = uint8(object.FlagDestroyed)
	flagPickupBallScoreMode4EA800          = uint32(noxflags.GameModeFlagBall)
	flagPickupBallScoreDelta4EA800         = int32(1)
	flagPickupBallScoreAudio4EA800         = uint32(sound.SoundBallHitGoal)
	flagBallGoalInformSubtype4EA800        = uint32(9) // GAME.EXE 004EA941 passes the MSG_INFORM subtype.
)

type flagBallGoalHooks4EA800[O, U, T, P comparable] struct {
	loadBallCache         func() uint32
	lookupType            func(string) uint32
	storeBallCache        func(uint32)
	loadClassLow          func(O) uint8
	unitIsGameBall        func(O) int32
	firstOwned            func(O) O
	nextOwned             func(O) O
	loadTypeInd           func(O) uint16
	loadUpdate            func(O) U
	loadLastCarrier       func(U) O
	loadFlagsLow          func(O) uint8
	storeLastCarrier      func(U, O)
	loadTeamID            func(O) uint8
	teamByID              func(uint8) T
	nextTeam              func(T) T
	firstTeam             func() T
	loadTeamIDValue       func(T) uint8
	gameData              func(uint32) uint16
	changeScore           func(O, int32)
	reportLesson          func(O)
	loadTeamScore         func(T) int32
	changeTeamScore       func(T, int32)
	observerMode          func() uint32
	playerFromUpdate      func(U) P
	observerUpdate        func(P, P)
	audio                 func(uint32, O)
	loadNetCode           func(O) uint32
	informScore           func(uint32, uint32, uint32)
	pointFX               func(uint32, O)
	setGameFlags          func(uint32)
	flagBallWinner        func(T)
	loadStartCache        func() uint32
	storeStartCache       func(uint32)
	firstObject           func() O
	nextObject            func(O) O
	randomInt             func(int32, int32) int32
	clearOwner            func(O)
	recordCarrier         func(O, O)
	changeObjectTeam      func(O, uint32)
	setHPMax              func(O)
	ticks                 func() uint64
	storeLastActiveMillis func(U, uint64)
	moveToMarker          func(O, O)
	ballStatus            func(uint32, uint32)
	clearMotion           func(O)
}

// GAME.EXE 004EA800 (PE32 file offset 0xEA800) resolves the ball, awards the
// goal and returns the ball to a start marker. The flag collision caller
// discards the original register result.
func handleFlagBallGoalCollision_4EA800[O, U, T, P comparable, C any](
	goal, collider O,
	_ C,
	hooks flagBallGoalHooks4EA800[O, U, T, P],
) {
	ball := resolveFlagBallAtGoal_4EA800(collider, hooks)
	var zeroObject O
	if ball == zeroObject {
		return
	}
	if !awardFlagBallGoal_4EA874(goal, ball, hooks) {
		return
	}
	returnScoredGameBall_4EA994(ball, hooks)
}

func resolveFlagBallAtGoal_4EA800[O, U, T, P comparable](
	target O,
	hooks flagBallGoalHooks4EA800[O, U, T, P],
) O {
	if hooks.loadBallCache() == 0 {
		ind := hooks.lookupType(flagPickupBallGameBallName4EA800)
		hooks.storeBallCache(ind)
	}

	ball := target
	if hooks.loadClassLow(target)&flagPickupBallPlayerClass4EA800 != 0 {
		var zeroObject O
		if hooks.unitIsGameBall(target) == 0 {
			return zeroObject
		}
		ball = hooks.firstOwned(target)
		if ball == zeroObject {
			return zeroObject
		}
		for {
			ballType := hooks.loadBallCache()
			if uint32(hooks.loadTypeInd(ball)) == ballType {
				break
			}
			ball = hooks.nextOwned(ball)
			if ball == zeroObject {
				return zeroObject
			}
		}
	}
	return ball
}

// GAME.EXE 004EA874 (PE32 file offset 0xEA874) credits the last carrier if
// their team is the next active team after the goal's team, with wraparound.
func awardFlagBallGoal_4EA874[O, U, T, P comparable](
	goal, ball O,
	hooks flagBallGoalHooks4EA800[O, U, T, P],
) bool {
	var zeroObject O
	update := hooks.loadUpdate(ball)
	lastCarrier := hooks.loadLastCarrier(update)
	if lastCarrier != zeroObject && hooks.loadFlagsLow(lastCarrier)&flagBallGoalDestroyedCarrierFlag4EA800 != 0 {
		hooks.storeLastCarrier(update, zeroObject)
	}

	goalTeam := hooks.teamByID(hooks.loadTeamID(goal))
	scoringTeam := hooks.nextTeam(goalTeam)
	var zeroTeam T
	if scoringTeam == zeroTeam {
		scoringTeam = hooks.firstTeam()
	}

	lastCarrier = hooks.loadLastCarrier(update)
	if lastCarrier == zeroObject {
		return false
	}
	if hooks.loadTeamID(lastCarrier) != hooks.loadTeamIDValue(scoringTeam) {
		return false
	}

	scoreLimit := int32(hooks.gameData(flagPickupBallScoreMode4EA800))
	hooks.changeScore(lastCarrier, flagPickupBallScoreDelta4EA800)
	hooks.reportLesson(lastCarrier)
	teamScore := hooks.loadTeamScore(scoringTeam)
	hooks.changeTeamScore(scoringTeam, teamScore+flagPickupBallScoreDelta4EA800)
	if hooks.observerMode() != 0 {
		carrierUpdate := hooks.loadUpdate(lastCarrier)
		var zeroUpdate U
		if carrierUpdate != zeroUpdate {
			player := hooks.playerFromUpdate(carrierUpdate)
			var zeroPlayer P
			hooks.observerUpdate(player, zeroPlayer)
		}
	}

	hooks.audio(flagPickupBallScoreAudio4EA800, goal)
	carrierNetCode := hooks.loadNetCode(lastCarrier)
	scoringTeamID := uint32(hooks.loadTeamIDValue(scoringTeam))
	hooks.informScore(flagBallGoalInformSubtype4EA800, carrierNetCode, scoringTeamID)
	hooks.pointFX(uint32(netmsg.MSG_FX_WHITE_FLASH), ball)

	if scoreLimit > 0 {
		for candidate := hooks.firstTeam(); candidate != zeroTeam; candidate = hooks.nextTeam(candidate) {
			if hooks.loadTeamScore(candidate) >= scoreLimit {
				hooks.setGameFlags(uint32(noxflags.GameRoundEnded))
				hooks.flagBallWinner(candidate)
				break
			}
		}
	}
	return true
}

// GAME.EXE 004EA994 (PE32 file offset 0xEA994) selects a start marker after a goal.
func returnScoredGameBall_4EA994[O, U, T, P comparable](
	ball O,
	hooks flagBallGoalHooks4EA800[O, U, T, P],
) {
	if hooks.loadStartCache() == 0 {
		ind := hooks.lookupType(flagPickupBallStartName4EA800)
		hooks.storeStartCache(ind)
	}

	var zeroObject O
	var markerCount int32
	for obj := hooks.firstObject(); obj != zeroObject; obj = hooks.nextObject(obj) {
		startType := hooks.loadStartCache()
		if uint32(hooks.loadTypeInd(obj)) == startType {
			markerCount++
		}
	}

	selectedMarker := hooks.randomInt(0, markerCount-1)
	for marker := hooks.firstObject(); marker != zeroObject; marker = hooks.nextObject(marker) {
		startType := hooks.loadStartCache()
		if uint32(hooks.loadTypeInd(marker)) != startType {
			continue
		}
		if selectedMarker == 0 {
			placeScoredGameBallAtStart_4EAA29(ball, marker, hooks)
			return
		}
		selectedMarker--
	}
}

// GAME.EXE 004EAA29 (PE32 file offset 0xEAA29) clears possession and restores the ball at its start.
func placeScoredGameBallAtStart_4EAA29[O, U, T, P comparable](
	ball, marker O,
	hooks flagBallGoalHooks4EA800[O, U, T, P],
) {
	var zeroObject O
	update := hooks.loadUpdate(ball)
	hooks.clearOwner(ball)
	hooks.recordCarrier(ball, zeroObject)
	netCode := hooks.loadNetCode(ball)
	hooks.changeObjectTeam(ball, netCode)
	hooks.setHPMax(ball)
	nowMillis := hooks.ticks()
	hooks.storeLastActiveMillis(update, nowMillis)
	hooks.moveToMarker(ball, marker)
	hooks.ballStatus(GameBallAtHome, 0)
	hooks.pointFX(uint32(netmsg.MSG_FX_BLUE_SPARKS), ball)
	hooks.clearMotion(ball)
}
