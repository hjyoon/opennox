package opennox

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) enterObserverMode_4E6860(player *server.Player, showJumpPrompt, forceEntry int) int {
	return enterObserverMode_4E6860(player, showJumpPrompt, forceEntry, enterObserverModeHooks_4E6860{
		abilityActive: func(unit *server.Object) int {
			return bool2int(s.Abils.IsAnyActive(unit))
		},
		isMonsterBot: func(unit *server.Object) bool {
			return unit.Update == legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20()
		},
		gameFlag: func(mask noxflags.GameFlag) bool {
			return legacy.GameFlagsInWorld_40A5B0(s.Server).Has(mask)
		},
		ensureCrownID:    s.Types.InitObserverCrownType_752948,
		ensureGameBallID: s.Types.InitObserverGameBallType_752944,
		crownID:          s.Types.ObserverCrownType_752948,
		gameBallID:       s.Types.ObserverGameBallType_752944,
		dropCrown: func(carrier, crown *server.Object, dropPosition *types.Pointf) {
			legacy.DropCrown_4ED5E0(carrier, crown, dropPosition)
		},
		clearOwner: func(item *server.Object) {
			item.SetOwner(nil)
		},
		gameBallDropped: func() {
			legacy.UpdateGameBallStatusInWorld_4E8290(s.Server, server.GameBallAway, 0)
		},
		dropFlag: func(carrier, flag *server.Object, dropPosition *types.Pointf) {
			legacy.ObjectDropDispatchCall4ED790(carrier, flag, dropPosition)
		},
		possessedUnit:   observedCreature_4DDF30,
		clearPossession: clearCreatureObservation_4DDEF0,
		markObserverStatus: func(player *server.Player) {
			legacy.SetPlayerStatusInWorld_4174F0(s.Server, player, server.PlayerStatusObserver)
		},
		hasMatchOpponents: func() int {
			return legacy.HasMatchOpponentsInWorld_40A8A0(s.Server)
		},
		resetMatchTimer: func() {
			legacy.SetMatchTimerEnabledInWorld_40A1F0(s.Server, 0)
		},
		resetPlayerScores: func() {
			legacy.ResetPlayerScoresInWorld_416E50(s.Server, 1)
		},
		resetTeams: func() {
			s.ResetTeamScores_417D00()
		},
		resetSuddenDeath: func() {
			legacy.ResetSuddenDeathInWorld_40A970(s.Server)
		},
		inform: func(ind ntype.PlayerInd, code byte, value uint32) {
			s.NetInformTextMsg(ind, code, int(value))
		},
		applyInvisible: func(unit *server.Object) {
			legacy.ApplyUnitBuffInWorld_4FF380(s.Server, unit, server.ENCHANT_INVISIBLE, 0, 5)
		},
		unlockCamera:         playerCameraUnlock_4E6040,
		leaveMonsterObserver: s.PlayerLeaveMonsterObserver,
		removeSpawned:        legacy.Nox_xxx_playerRemoveSpawnedStuff_4E5AD0,
		setObserverUpdate: func(unit *server.Object) {
			_ = updatePlayerObserver_4E62F0
			unit.SetUpdate(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0())
		},
		resetCamping: s.ResetPlayerCamping_4D7E50,
	})
}
