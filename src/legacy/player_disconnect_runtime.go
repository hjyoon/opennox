package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// ReleaseDisconnectedPlayer_4DE7C0 removes the departing unit and releases
// the recipient's state at GAME.EXE 004DE7C0, PE32 file offset 0xDE7C0.
func ReleaseDisconnectedPlayer_4DE7C0(playerIndex ntype.PlayerInd) {
	releaseDisconnectedPlayer_4DE7C0(int32(playerIndex))
}

func releaseDisconnectedPlayer_4DE7C0(playerIndex int32) {
	game := GetServer()
	world := game.S()
	departingPlayer := world.Players.ByInd(ntype.PlayerInd(playerIndex))
	game.Nox_script_event_playerLeave(departingPlayer)
	releaseDepartureResources_4DE7D0(departingPlayer, playerIndex)
	announceAndRemoveDepartingPlayer_4DE927(game, world, departingPlayer, playerIndex)
	world.ClearQuestPeerReports_4DE965(int(playerIndex))
	updateMatchAfterDeparture_4DE99D(world)

	clearImportantPacketRecipient_4E55F0(uint8(playerIndex))
	resetImportantPlayerRate_4E4F40(playerIndex)
	resetImportantPlayerCounter_4E4F30(playerIndex)
	refreshInternetSettingsAfterDeparture_4DEA00()
	if noxflags.HasGame(noxflags.GameModeQuest) {
		resumeQuestAfterDisconnect4DE7C0(world)
	}
}

func releaseDepartureResources_4DE7D0(departingPlayer *server.Player, playerIndex int32) {
	if HasRemoteConsoleAccess_4D12A0(int(playerIndex)) != 0 {
		revokeRemoteConsoleAccess_4D1250(playerIndex)
	}
	if departingPlayer.PrivateTeamID != 0 {
		if teamRecord := privatePlayerRecords4259C0.find(int32(departingPlayer.PrivateTeamID)); teamRecord != nil {
			privatePlayerRecords4259C0.removeChild(teamRecord, playerIndex)
		}
	}

	departingUpdate := departingPlayer.PlayerUnit.UpdateDataPlayer()
	if departingUpdate.TradeSession != nil {
		CancelTradeSession_510DC0(departingUpdate.TradeSession)
	}
	departingUpdate.TradeSession = nil
	ReleaseCachedQuestShopSession_510E20(departingPlayer.Index())
	ClearMagicWallRecipientBits_4FF990(uint32(1) << (departingPlayer.PlayerInd & 31))
	if disconnectDedicatedBuild || !noxflags.HasGame(noxflags.GameClient) {
		departingPlayer.ClearActiveSlot_4DE85E()
	}
	clearDisconnectedPlayerProtection4DE7C0(departingPlayer)
}

func announceAndRemoveDepartingPlayer_4DE927(game Server, world *server.Server, departingPlayer *server.Player, playerIndex int32) {
	packet := [3]byte{byte(netmsg.MSG_PLAYER_QUIT)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(world.GetUnitNetCode(departingPlayer.PlayerUnit)))
	QueueImportantPacket_4E5030(int(playerIndex)|server.ImportantExcludeRecipient, packet[:], nil, 0, server.ImportantPacketUnsequenced)
	game.DelayedDelete(departingPlayer.PlayerUnit)
	departingPlayer.PlayerUnit = nil
}

func updateMatchAfterDeparture_4DE99D(world *server.Server) {
	if hasMatchOpponentsNative40A8A0() != 0 {
		if noxflags.HasGame(noxflags.GameModeElimination) && int32(ShutdownRequested_446180()) == 0 && countRoundParticipantsNative_40A770() == 1 {
			deathmatchLowScoreWinnerCall5095E0()
		}
		return
	}
	setMatchTimerEnabledNative_40A1F0(0)
	resetPlayerScores_416E50(1)
	world.ResetTeamScores_417D00()
	resetSuddenDeathNative40A970()
}

func refreshInternetSettingsAfterDeparture_4DEA00() {
	if ConnectionMode_43AF70() == 1 {
		RefreshGameSettings_4161E0()
		PublishUpdatedWOLRules_416690()
	}
}

func clearDisconnectedPlayerProtection4DE7C0(player *server.Player) {
	tokens := [...]*uint32{
		&player.ProtUnitHPCur, &player.ProtUnitHPMax, &player.ProtUnitManaCur, &player.ProtUnitManaMax,
		&player.ProtUnitExperience, &player.ProtUnitMass, &player.ProtUnitBuffs, &player.ProtPlayerClass,
		&player.ProtPlayerSpeedStat, &player.ProtPlayerStrength, &player.ProtPlayerOrigName,
		&player.ProtInventoryItems, &player.ProtSpellLevels, &player.ProtPlayerGold, &player.ProtBeastGuides, &player.ProtPlayerLevel,
	}
	for _, token := range tokens {
		if removePlayerProtectionRecord(*token) != 0 {
			*token = 0
		}
	}
}

func resumeQuestAfterDisconnect4DE7C0(world *server.Server) {
	switch {
	case world.QuestAllPlayersExited4E9010() == 1:
		GetServer().SwitchMap(GoStringP(memmap.PtrOff(0x5D4594, questTransitionMapFilenameOffset_7531F8)))
	case questMaybeWarp4E8F60(world) == 1:
		ResetAllQuestStats_4D60B0()
		SetQuestRestoreQueued_4D76E0(1)
		stage := questStageNative4E3CC0()
		setQuestStageNative4E3CD0(Nox_server_questNextStageThreshold_4D74F0(stage) - 1)
		GetServer().SwitchMap(GoStringP(memmap.PtrOff(0x5D4594, questTransitionMapFilenameOffset_7531F8)))
	default:
		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			if unit.UpdateDataPlayer().QuestExit != nil {
				world.QuestExitCountdown4E8E60(questExitCountdownRuntime4E8E60())
				break
			}
		}
	}
}

func questMaybeWarp4E8F60(world *server.Server) int32 {
	return world.QuestMaybeWarp4E8F60(server.QuestMaybeWarpRuntime4E8F60{
		CurrentQuestStage: func() uint32 {
			return uint32(questStageNative4E3CC0())
		},
		NextStageThreshold: func(stage uint32) uint32 {
			return uint32(Nox_server_questNextStageThreshold_4D74F0(int32(stage)))
		},
	})
}
