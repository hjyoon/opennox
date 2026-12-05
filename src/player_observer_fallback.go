package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// playerObserverFallback_4E6150 follows the search at PE32 offset 0xE6150. The
// GameBall type cache is initialized before the player is read, and exhausting
// an initial player scan falls back through GameBall before scanning from the
// first player unit again.
func playerObserverFallback_4E6150(
	observer *server.Player,
	ensureGameBallID func(),
	hasFlagBall func() bool,
	findGameBall func() *server.Object,
	firstPlayerUnit func() *server.Object,
	nextPlayerUnit func(*server.Object) *server.Object,
	playerByNetCode func(uint32) *server.Player,
) *server.Object {
	ensureGameBallID()
	currentTarget := observer.CameraFollowTarget

	var candidate *server.Object
	switch {
	case currentTarget != nil && currentTarget.ObjClass.Has(object.ClassPlayer):
		candidate = nextPlayerUnit(currentTarget)
	case currentTarget == nil && hasFlagBall():
		candidate = findGameBall()
		if candidate == nil {
			candidate = firstPlayerUnit()
		}
	default:
		candidate = firstPlayerUnit()
	}

	if candidate != nil {
		if !candidate.ObjClass.Has(object.ClassPlayer) {
			return candidate
		}
		if candidate = firstEligibleObserverPlayer_4E6150(candidate, nextPlayerUnit, playerByNetCode); candidate != nil {
			return candidate
		}
	}
	if ball := findGameBall(); ball != nil {
		return ball
	}
	return firstEligibleObserverPlayer_4E6150(firstPlayerUnit(), nextPlayerUnit, playerByNetCode)
}

func firstEligibleObserverPlayer_4E6150(
	candidate *server.Object,
	nextPlayerUnit func(*server.Object) *server.Object,
	playerByNetCode func(uint32) *server.Player,
) *server.Object {
	for candidate != nil {
		player := playerByNetCode(candidate.NetCode)
		// GAME.EXE 004E61B1 and 004E6208 test FlagDestroyed before reading player status.
		if !candidate.ObjFlags.Has(object.FlagDestroyed) && player.StatusFlags&server.PlayerStatusObserver == 0 {
			return candidate
		}
		candidate = nextPlayerUnit(candidate)
	}
	return nil
}
