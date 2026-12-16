package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

const (
	questExitTimerBalance4E8E60 = "QuestExitTimerStart"
	questExitCountdownID4E8E60  = "objcoll.c:ExitCountdown"
	questExitRecipient4E8E60    = int32(255)
)

type questExitCountdownHooks4E8E60[O comparable, U, P any] struct {
	balanceFloat              func(string) float64
	floatToInt                func(float32) int32
	matchTimerEnabled         func() int32
	matchTimerRemainingMillis func() int32
	firstUnit                 func() O
	nextUnit                  func(O) O
	loadUpdateData            func(O) U
	loadPlayer                func(U) P
	loadQuestState            func(P) uint32
	loadQuestExit             func(U) O
	setMatchTimerEnabled      func(int32) int32
	countdownOverrideActive   func() int32
	startCountdownOverride    func(int32, string)
	sendGauntlet              func(int32) int32
}

// questExitCountdown4E8E60 preserves GAME.EXE 004E8E60. It derives the
// countdown from the exact-one Quest players and the subset standing in a
// Quest exit. An active timer replaces the balance seconds with signed
// milliseconds/1000. The proportional deduction is spilled to binary32 and
// truncated in the original gameplay x87 mode.
func questExitCountdown4E8E60[O comparable, U, P any](
	hooks questExitCountdownHooks4E8E60[O, U, P],
) int32 {
	seconds := hooks.floatToInt(legacycrt.Float32TowardZero(hooks.balanceFloat(questExitTimerBalance4E8E60)))
	if hooks.matchTimerEnabled() != 0 {
		seconds = hooks.matchTimerRemainingMillis() / 1000
	}

	var zero O
	unit := hooks.firstUnit()
	if unit == zero {
		return hooks.setMatchTimerEnabled(0)
	}

	var total int32
	var ready int32
	for unit != zero {
		update := hooks.loadUpdateData(unit)
		player := hooks.loadPlayer(update)
		if hooks.loadQuestState(player) == 1 {
			total++
			if hooks.loadQuestExit(update) != zero {
				ready++
			}
		}
		unit = hooks.nextUnit(unit)
	}
	if total == 0 {
		return hooks.setMatchTimerEnabled(0)
	}

	ratio := legacycrt.Div53TowardZero(float64(ready), float64(total))
	portion := legacycrt.Mul53TowardZero(ratio, float64(seconds))
	scaled := hooks.floatToInt(legacycrt.Float32TowardZero(portion))
	candidate := seconds - scaled
	if candidate < seconds {
		seconds = candidate
	} else {
		result := hooks.countdownOverrideActive()
		if result != 0 {
			return result
		}
	}

	hooks.startCountdownOverride(seconds, questExitCountdownID4E8E60)
	return hooks.sendGauntlet(questExitRecipient4E8E60)
}
