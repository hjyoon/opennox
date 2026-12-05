package server

import "github.com/opennox/libs/object"

type gameBallCarrierRecordHooks4EB9B0[O comparable, D any] struct {
	loadUpdateData   func(O) D
	findPlayer       func(O) O
	loadClassLow     func(O) uint8
	storeLastCarrier func(D, O)
	loadTeamID       func(O) uint8
	storeTeamID      func(D, uint32)
	loadFrame        func() uint32
	storeFrame       func(D, uint32)
}

// GAME.EXE 004EB9B0 (PE32 file offset 0xEB9B0) records the player resolved
// from a candidate's owner chain. A failed lookup clears the carrier and team
// while retaining the previous frame. The return value is the lookup result.
func recordGameBallCarrier_4EB9B0[O comparable, D any](
	ball, candidate O,
	hooks gameBallCarrierRecordHooks4EB9B0[O, D],
) O {
	update := hooks.loadUpdateData(ball)
	var zero O
	resolvedCarrier := candidate
	if candidate != zero {
		resolvedCarrier = hooks.findPlayer(candidate)
		if resolvedCarrier != zero && hooks.loadClassLow(resolvedCarrier)&uint8(object.ClassPlayer) != 0 {
			hooks.storeLastCarrier(update, resolvedCarrier)
			hooks.storeTeamID(update, uint32(hooks.loadTeamID(resolvedCarrier)))
			hooks.storeFrame(update, hooks.loadFrame())
			return resolvedCarrier
		}
	}
	hooks.storeLastCarrier(update, zero)
	hooks.storeTeamID(update, 0)
	return resolvedCarrier
}
