package opennox

import "github.com/opennox/opennox/v1/server"

// retargetObserversWatchingObject_4E60A0 walks the player list at PE32 offset 0xE60A0.
// The successor is read after a matching observer has switched targets.
func retargetObserversWatchingObject_4E60A0(
	departingTarget *server.Object,
	firstPlayer func() *server.Player,
	nextPlayer func(*server.Player) *server.Player,
	retarget func(*server.Player),
) {
	for observer := firstPlayer(); observer != nil; observer = nextPlayer(observer) {
		if observer.CameraFollowTarget == departingTarget {
			retarget(observer)
		}
	}
}

// retargetObserverCamera_4E60E0 selects the next target at PE32 offset 0xE60E0.
// The original reloads PlayerUnit before clearing, unlocking and following.
func retargetObserverCamera_4E60E0(
	observer *server.Player,
	getObservedCreature func(*server.Object) *server.Object,
	findNextCreature func(*server.Player) *server.Object,
	clearCreatureObservation func(*server.Object),
	findFallback func(*server.Player) *server.Object,
	unlockCamera func(*server.Object),
	followTarget func(*server.Object, *server.Object),
) {
	playerUnit := observer.PlayerUnit
	if playerUnit == nil {
		return
	}
	var nextTarget *server.Object
	if getObservedCreature(playerUnit) != nil {
		nextTarget = findNextCreature(observer)
		if nextTarget == nil {
			clearCreatureObservation(observer.PlayerUnit)
			return
		}
	} else {
		nextTarget = findFallback(observer)
	}
	unlockCamera(observer.PlayerUnit)
	followTarget(observer.PlayerUnit, nextTarget)
}
