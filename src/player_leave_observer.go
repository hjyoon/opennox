package opennox

import (
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type playerLeaveObserverHooks_4E6AA0 struct {
	isMonsterBot    func(*server.Object) bool
	unsetStatus     func(*server.Player, uint32)
	disableEnchant  func(*server.Object, server.EnchantID)
	setPlayerUpdate func(*server.Object)
	markUpdate      func(*server.Object)
	gameFlag        func(noxflags.GameFlag) bool
	gameplayFlag    func(noxflags.GameplayFlag) bool
	teamCrown       func(*server.Object) *server.Object
	pickupTeamCrown func(*server.Object, *server.Object)
	questListed     func(*server.Player) int
	rememberQuest   func(*server.Player)
	firstPlayerUnit func() *server.Object
	nextPlayerUnit  func(*server.Object) *server.Object
	reportEnchant   func(ntype.PlayerInd, *server.Object)
}

// playerLeaveObserver_4E6AA0 resumes player control at PE32 file offset 0xE6AA0.
// The initial unit drives the update swap. Crown and replication callbacks
// read the current PlayerUnit and PlayerInd.
func playerLeaveObserver_4E6AA0(observer *server.Player, hooks playerLeaveObserverHooks_4E6AA0) {
	if observer == nil {
		return
	}
	observingUnit := observer.PlayerUnit
	if observingUnit == nil || hooks.isMonsterBot(observingUnit) {
		return
	}

	hooks.unsetStatus(observer, server.PlayerStatusObserver|server.PlayerStatusEliminated|server.PlayerStatusRoundEntryRestricted)
	hooks.disableEnchant(observingUnit, server.ENCHANT_INVISIBLE)
	objectFlags := observingUnit.ObjFlags
	hooks.setPlayerUpdate(observingUnit)
	observingUnit.ObjFlags = objectFlags &^ object.FlagNoCollide
	hooks.markUpdate(observer.PlayerUnit)

	if hooks.gameFlag(noxflags.GameModeKOTR) && hooks.gameplayFlag(noxflags.GameplayUseTeams) {
		crown := hooks.teamCrown(observer.PlayerUnit)
		if crown != nil && crown.InvHolder == nil {
			hooks.pickupTeamCrown(observer.PlayerUnit, crown)
		}
	}
	if hooks.gameFlag(noxflags.GameIndividualLadder|noxflags.GameClanLadder) && hooks.questListed(observer) == 0 {
		hooks.rememberQuest(observer)
	}
	if hooks.gameFlag(noxflags.GameModeQuest) {
		for questUnit := hooks.firstPlayerUnit(); questUnit != nil; questUnit = hooks.nextPlayerUnit(questUnit) {
			if questUnit.UpdateDataPlayer().Player.QuestParticipation == 1 {
				hooks.reportEnchant(ntype.PlayerInd(observer.PlayerInd), questUnit)
			}
		}
	}
}
