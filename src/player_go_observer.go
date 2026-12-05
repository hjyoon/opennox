package opennox

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type enterObserverModeHooks_4E6860 struct {
	abilityActive        func(*server.Object) int
	isMonsterBot         func(*server.Object) bool
	gameFlag             func(noxflags.GameFlag) bool
	ensureCrownID        func()
	ensureGameBallID     func()
	crownID              func() uint32
	gameBallID           func() uint32
	dropCrown            func(*server.Object, *server.Object, *types.Pointf)
	clearOwner           func(*server.Object)
	gameBallDropped      func()
	dropFlag             func(*server.Object, *server.Object, *types.Pointf)
	possessedUnit        func(*server.Object) *server.Object
	clearPossession      func(*server.Object)
	markObserverStatus   func(*server.Player)
	hasMatchOpponents    func() int
	resetMatchTimer      func()
	resetPlayerScores    func()
	resetTeams           func()
	resetSuddenDeath     func()
	inform               func(ntype.PlayerInd, byte, uint32)
	applyInvisible       func(*server.Object)
	unlockCamera         func(*server.Object)
	leaveMonsterObserver func(*server.Player)
	removeSpawned        func(*server.Object)
	setObserverUpdate    func(*server.Object)
	resetCamping         func(*server.Object)
}

// enterObserverMode_4E6860 preserves GAME.EXE's cached unit and update data
// and the deliberate PlayerUnit reloads around callbacks. MSG_INFORM subtype
// 12 carries the full 32-bit showJumpPrompt value. A nonzero forceEntry skips
// the active-ability check and the Flag Ball camera fallback.
func enterObserverMode_4E6860(
	player *server.Player,
	showJumpPrompt, forceEntry int,
	hooks enterObserverModeHooks_4E6860,
) int {
	if player == nil {
		return 1
	}
	unit := player.PlayerUnit
	if unit == nil {
		return 1
	}
	// GAME.EXE reads +748 before either early-return callback and uses this
	// exact pointer to clear ActiveGlyphCount near the end of the function.
	entryUpdate := (*server.PlayerUpdateData)(unit.UpdateData)
	if forceEntry == 0 && hooks.abilityActive(unit) == 1 {
		return 0
	}
	if hooks.isMonsterBot(unit) {
		return 0
	}

	if hooks.gameFlag(noxflags.GameModeKOTR | noxflags.GameModeCTF | noxflags.GameModeFlagBall) {
		hooks.ensureCrownID()
		hooks.ensureGameBallID()
		// The initial owner and the owner passed to each drop callback are
		// separate PlayerUnit reads in the original function.
		for owned := player.PlayerUnit.FirstOwned(); owned != nil; {
			crownTypeID := hooks.crownID()
			typeID := uint32(owned.TypeInd)
			if typeID == crownTypeID {
				owner := player.PlayerUnit
				hooks.dropCrown(owner, owned, &owner.WorldPosition)
			} else if typeID == hooks.gameBallID() {
				flags := owned.ObjFlags &^ object.FlagNoCollide
				owned.DamageSource = nil
				owned.ObjFlags = flags
				hooks.clearOwner(owned)
				hooks.gameBallDropped()
			} else if owned.ObjClass&object.ClassFlag != 0 {
				owner := player.PlayerUnit
				hooks.dropFlag(owner, owned, &owner.WorldPosition)
			}
			// Drop and owner callbacks may rewrite the owned list.
			owned = owned.OwnedNext
		}
	}

	if hooks.possessedUnit(player.PlayerUnit) != nil {
		hooks.clearPossession(player.PlayerUnit)
	}
	hooks.markObserverStatus(player)
	if hooks.hasMatchOpponents() == 0 && !hooks.gameFlag(noxflags.GameModeQuest) {
		hooks.resetMatchTimer()
		hooks.resetPlayerScores()
		hooks.resetTeams()
		hooks.resetSuddenDeath()
	}
	hooks.inform(ntype.PlayerInd(player.PlayerInd), 12, uint32(showJumpPrompt))
	hooks.applyInvisible(unit)
	unit.ObjFlags |= object.FlagNoCollide
	player.ViewCenterPos.X = unit.WorldPosition.X
	player.ViewCenterPos.Y = unit.WorldPosition.Y
	hooks.unlockCamera(unit)
	if hooks.gameFlag(noxflags.GameModeCoop) {
		player.ObserverFreeCamera = 1
		player.CameraFollowTarget = nil
	} else if hooks.gameFlag(noxflags.GameModeFlagBall) && forceEntry == 0 {
		hooks.leaveMonsterObserver(player)
	}
	hooks.removeSpawned(unit)
	// 004E6A78 is a byte store even though ActiveGlyphCount occupies a uint32 slot.
	*(*uint8)(unsafe.Pointer(&entryUpdate.ActiveGlyphCount)) = 0
	hooks.setObserverUpdate(unit)
	hooks.resetCamping(unit)
	return 1
}
