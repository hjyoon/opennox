package opennox

import (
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

// enterObserverMode_4E6860 starts spectating at PE32 offset 0xE6860. MSG_INFORM
// subtype 12 carries the full 32-bit jump prompt. Forced entry skips the
// active-ability check and the Flag Ball camera fallback.
func enterObserverMode_4E6860(
	player *server.Player,
	showJumpPrompt, forceEntry int,
	hooks enterObserverModeHooks_4E6860,
) int {
	if player == nil {
		return 1
	}
	entryUnit := player.PlayerUnit
	if entryUnit == nil {
		return 1
	}
	// 004E687C saves the update data that 004E6A78 uses to clear the glyph count.
	entryUpdate := (*server.PlayerUpdateData)(entryUnit.UpdateData)
	forcedEntry := uint32(forceEntry) != 0
	if !forcedEntry && hooks.abilityActive(entryUnit) == 1 {
		return 0
	}
	if hooks.isMonsterBot(entryUnit) {
		return 0
	}

	if hooks.gameFlag(noxflags.GameModeKOTR | noxflags.GameModeCTF | noxflags.GameModeFlagBall) {
		hooks.ensureCrownID()
		hooks.ensureGameBallID()
		// The initial owner and the owner passed to each drop callback are
		// separate PlayerUnit reads in the original function.
		for ownedObject := player.PlayerUnit.FirstOwned(); ownedObject != nil; {
			crownTypeIndex := hooks.crownID()
			ownedTypeIndex := uint32(ownedObject.TypeInd)
			if ownedTypeIndex == crownTypeIndex {
				carrier := player.PlayerUnit
				hooks.dropCrown(carrier, ownedObject, &carrier.WorldPosition)
			} else if ownedTypeIndex == hooks.gameBallID() {
				ballFlags := ownedObject.ObjFlags &^ object.FlagNoCollide
				ownedObject.DamageSource = nil
				ownedObject.ObjFlags = ballFlags
				hooks.clearOwner(ownedObject)
				hooks.gameBallDropped()
			} else if ownedObject.ObjClass.Has(object.ClassFlag) {
				carrier := player.PlayerUnit
				hooks.dropFlag(carrier, ownedObject, &carrier.WorldPosition)
			}
			// Drop and owner callbacks may rewrite the owned list.
			ownedObject = ownedObject.OwnedNext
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
	hooks.applyInvisible(entryUnit)
	entryUnit.ObjFlags |= object.FlagNoCollide
	player.ViewCenterPos = entryUnit.WorldPosition
	hooks.unlockCamera(entryUnit)
	if hooks.gameFlag(noxflags.GameModeCoop) {
		player.ObserverFreeCamera = 1
		player.CameraFollowTarget = nil
	} else if hooks.gameFlag(noxflags.GameModeFlagBall) && !forcedEntry {
		hooks.leaveMonsterObserver(player)
	}
	hooks.removeSpawned(entryUnit)
	// 004E6A78 is a byte store even though ActiveGlyphCount occupies a uint32 slot.
	entryUpdate.ActiveGlyphCount &^= 0xff
	hooks.setObserverUpdate(entryUnit)
	hooks.resetCamping(entryUnit)
	return 1
}
