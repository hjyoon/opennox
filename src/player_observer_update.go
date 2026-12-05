package opennox

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// playerObserverPrepare_4E62F0 preserves the original four-slot cleanup and
// the otherwise redundant replay camera copy. Keeping the two camera reads is
// important because the replay path performs both of them in GAME.EXE.
func playerObserverPrepare_4E62F0(
	markers *[4]*server.Object,
	needSync func(),
	replayRead bool,
	cameraTarget func() *server.Object,
	setCameraPos func(types.Pointf),
) {
	for markerIndex, marker := range markers {
		if marker != nil && marker.ObjFlags.Has(object.FlagDestroyed) {
			markers[markerIndex] = nil
		}
	}
	needSync()
	if replayRead {
		playerObserverCopyCameraPos_4E62F0(cameraTarget, setCameraPos)
	}
	playerObserverCopyCameraPos_4E62F0(cameraTarget, setCameraPos)
}

func playerObserverCopyCameraPos_4E62F0(cameraTarget func() *server.Object, setCameraPos func(types.Pointf)) {
	if target := cameraTarget(); target != nil {
		setCameraPos(target.WorldPosition)
	}
}

// playerObserverClosestOwnedMonster_4E6800 searches the rectangle at PE32 offset 0xE6800.
// At 004E643B the search initializes 00752940 (best creature), 0075293C
// (squared distance), and 00752938 (owner). The x87 C0 test accepts a
// smaller or unordered distance.
func playerObserverClosestOwnedMonster_4E6800(
	owner *server.Object,
	center *types.Pointf,
	each func(types.Rectf, func(*server.Object) bool),
) *server.Object {
	var nearestCreature *server.Object
	bestDistanceSquared := float32(1e8)
	rect := types.RectFromPointsf(
		center.Sub(types.Pointf{X: 100, Y: 100}),
		center.Add(types.Pointf{X: 100, Y: 100}),
	)
	each(rect, func(candidate *server.Object) bool {
		if candidate.ObjClass&object.ClassMonster == 0 || candidate.ObjOwner == nil || candidate.ObjOwner != owner {
			return true
		}
		// The callback receives a pointer to Player.ViewCenterPos in GAME.EXE,
		// so it reloads the live center for every visited object.
		dx := float64(candidate.WorldPosition.X) - float64(center.X)
		dy := float64(candidate.WorldPosition.Y) - float64(center.Y)
		distanceSquared := dx*dx + dy*dy
		if !(distanceSquared >= float64(bestDistanceSquared)) {
			nearestCreature = candidate
			bestDistanceSquared = float32(distanceSquared)
		}
		return true
	})
	return nearestCreature
}

// playerObserverPanCamera_4E62F0 reproduces the x87 pan calculation. Cursor
// coordinates are explicitly int32 because the original fields are signed
// 32-bit integers even when the native Go int is 64 bits.
func playerObserverPanCamera_4E62F0(
	pos types.Pointf,
	cursorX, cursorY int32,
	valid func(types.Pointf) bool,
) (types.Pointf, bool) {
	const max = float64(30)
	scale := float64(float32(0.1))
	dx := float64(pos.X) - float64(cursorX)
	// GAME.EXE spills the Y delta through its float32 stack slot before it
	// compares or scales it. X remains in the x87 register stack.
	dy := float64(float32(float64(pos.Y) - float64(cursorY)))
	next := pos
	if dx > max {
		next.X = float32(float64(pos.X) - (dx-max)*scale)
	} else if dx < -max || math.IsNaN(dx) {
		// The second x87 comparison checks C0 only, so unordered follows the
		// same arithmetic path as a value below -max.
		next.X = float32(float64(pos.X) - (max+dx)*scale)
	}
	if dy > max {
		next.Y = float32(float64(pos.Y) - (dy-max)*scale)
	} else if dy < -max {
		next.Y = float32(float64(pos.Y) - (max+dy)*scale)
	}
	if !valid(next) {
		return pos, false
	}
	return next, true
}

// playerObserverMustLeaveForGameState_4E62F0 preserves the short-circuit
// order at 004E65C8..004E6614. It checks for remaining opponents when round
// entry is restricted and both earlier conditions are false.
func playerObserverMustLeaveForGameState_4E62F0(
	observer *server.Player,
	privateChatTeamsEnabled func() bool,
	clanLadderEnabled func() bool,
	hasMatchOpponents func() bool,
	canEnterMatch func(*server.Player) bool,
) bool {
	if privateChatTeamsEnabled() || clanLadderEnabled() ||
		observer.StatusFlags&server.PlayerStatusRoundEntryRestricted != 0 && hasMatchOpponents() {
		return !canEnterMatch(observer)
	}
	return false
}

type playerObserverQuestHooks_4E62F0 struct {
	loading       func(*server.Object)
	join          func() uint32
	joined        func(*server.Object)
	full          func(*server.Object)
	leaveWarpGate func(*server.Object)
	leave         func(*server.Player)
}

// playerObserverHandleQuest_4E62F0 returns true when the current control event
// is fully handled. PlayerUpdateData.Player is deliberately reloaded around
// callbacks, while leave receives the player cached by the outer function.
func playerObserverHandleQuest_4E62F0(
	unit *server.Object,
	ud *server.PlayerUpdateData,
	cachedPlayer *server.Player,
	event *server.PlayerCtrl,
	h playerObserverQuestHooks_4E62F0,
) bool {
	if ud.Player.QuestParticipation == 0 {
		if ud.QuestSavePending == 1 {
			h.loading(unit)
		} else {
			joinAllowed := h.join()
			ud.Player.QuestParticipation = joinAllowed
			if ud.Player.QuestParticipation == 1 {
				h.joined(unit)
			} else {
				h.full(unit)
			}
		}
	}
	if ud.QuestWarpGate != nil {
		h.leaveWarpGate(unit)
		return true
	}
	if ud.QuestExit != nil {
		h.leave(cachedPlayer)
		event.Active = false
		return true
	}
	if ud.Player.QuestParticipation == 0 {
		h.leave(cachedPlayer)
		event.Active = false
		return true
	}
	return false
}
