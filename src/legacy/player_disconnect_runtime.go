package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// ReleaseDisconnectedPlayer_4DE7C0 removes the departing unit and releases
// the recipient's state at GAME.EXE 004DE7C0, PE32 file offset 0xDE7C0.
func ReleaseDisconnectedPlayer_4DE7C0(playerIndex ntype.PlayerInd) {
	releaseDisconnectedPlayer_4DE7C0(int32(playerIndex))
}

func releaseDisconnectedPlayer_4DE7C0(playerIndex int32) {
	ReleaseDisconnectedPlayerInWorld_4DE7C0(GetServer(), &importantQueue, ntype.PlayerInd(playerIndex))
}

func ReleaseDisconnectedPlayerInWorld_4DE7C0(game Server, important *ImportantPacketQueue, index ntype.PlayerInd) {
	playerIndex := int32(index)
	world := game.S()
	departingPlayer := world.Players.ByInd(ntype.PlayerInd(playerIndex))
	game.Nox_script_event_playerLeave(departingPlayer)
	releaseDepartureResources_4DE7D0(game, departingPlayer, playerIndex)
	announceAndRemoveDepartingPlayer_4DE927(game, world, important, departingPlayer, playerIndex)
	world.ClearQuestPeerReports_4DE965(int(playerIndex))
	updateMatchAfterDeparture_4DE99D(world)

	important.ClearRecipient_4E55F0(index)
	important.ResetPlayerRate_4E4F40(index)
	important.ResetPlayerCounter_4E4F30(index)
	refreshWOLRulesAfterPlayerChange_4DE141(world)
	resumeQuestAfterDisconnect4DE7C0(game, world)
}

func releaseDepartureResources_4DE7D0(game Server, departingPlayer *server.Player, playerIndex int32) {
	if HasRemoteConsoleAccess_4D12A0(int(playerIndex)) != 0 {
		revokeRemoteConsoleAccess_4D1250(playerIndex)
	}
	if departingPlayer.PrivateTeamID != 0 {
		if teamRecord := privatePlayerRecords4259C0.find(int32(departingPlayer.PrivateTeamID)); teamRecord != nil {
			privatePlayerRecords4259C0.removePrivateTeamMember_425B60(teamRecord, playerIndex)
		}
	}

	departingUpdate := departingPlayer.PlayerUnit.UpdateDataPlayer()
	CancelTradeSessionInWorld_510DC0(game, departingUpdate.TradeSession)
	departingUpdate.TradeSession = nil
	if usesSharedMapState(game.S()) {
		ReleaseCachedQuestShopSession_510E20(departingPlayer.Index())
	} else {
		game.ClearQuestShopSessionNative510E20(departingPlayer.Index())
	}
	game.ClearMagicWallRecipientBits_4FF990(uint32(1) << (departingPlayer.PlayerInd & 31))
	if disconnectDedicatedBuild || !GameFlagsInWorld_40A5B0(game.S()).Has(noxflags.GameClient) {
		departingPlayer.ClearActiveSlot_4DE85E()
	}
	clearDisconnectedPlayerProtection4DE7C0(departingPlayer)
}

func announceAndRemoveDepartingPlayer_4DE927(game Server, world *server.Server, important *ImportantPacketQueue, departingPlayer *server.Player, playerIndex int32) {
	packet := [3]byte{byte(netmsg.MSG_PLAYER_QUIT)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(world.GetUnitNetCode(departingPlayer.PlayerUnit)))
	important.Queue_4E5030(int(playerIndex)|server.ImportantExcludeRecipient, packet[:], nil, 0, server.ImportantPacketUnsequenced)
	game.DelayedDelete(departingPlayer.PlayerUnit)
	departingPlayer.PlayerUnit = nil
}

func updateMatchAfterDeparture_4DE99D(world *server.Server) {
	if HasMatchOpponentsInWorld_40A8A0(world) != 0 {
		if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeElimination) &&
			int32(ShutdownRequested_446180()) == 0 && CountRoundParticipantsInWorld_40A770(world) == 1 {
			deathmatchLowScoreWinnerInWorld5095E0(world)
		}
		return
	}
	SetMatchTimerEnabledInWorld_40A1F0(world, 0)
	ResetPlayerScoresInWorld_416E50(world, 1)
	world.ResetTeamScores_417D00()
	ResetSuddenDeathInWorld_40A970(world)
}

func clearDisconnectedPlayerProtection4DE7C0(player *server.Player) {
	tokens := [...]*uint32{
		&player.ProtUnitHPCur, &player.ProtUnitHPMax, &player.ProtUnitManaCur, &player.ProtUnitManaMax,
		&player.ProtUnitExperience, &player.ProtUnitMass, &player.ProtUnitBuffs, &player.ProtPlayerClass,
		&player.ProtPlayerSpeedStat, &player.ProtPlayerStrength, &player.ProtPlayerOrigName,
		&player.ProtInventoryItems, &player.ProtSpellLevels, &player.ProtPlayerGold, &player.ProtBeastGuides, &player.ProtPlayerLevel,
	}
	for _, token := range tokens {
		if removePlayerProtectionRecord_56F510(*token) != 0 {
			*token = 0
		}
	}
}

func resumeQuestAfterDisconnect4DE7C0(game Server, world *server.Server) {
	// Quest progression uses the active application's stage and next-map buffer.
	if !usesSharedMapState(world) || !noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	switch {
	case world.QuestAllPlayersExited4E9010() == 1:
		game.SwitchMap(questTransitionMapName_4E8E50())
	case questMaybeWarp4E8F60(world) == 1:
		ResetAllQuestStats_4D60B0()
		SetQuestRestoreQueued_4D76E0(1)
		stage := questStageNative4E3CC0()
		setQuestStageNative4E3CD0(Nox_server_questNextStageThreshold_4D74F0(stage) - 1)
		game.SwitchMap(questTransitionMapName_4E8E50())
	default:
		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			if unit.UpdateDataPlayer().QuestExit != nil {
				world.QuestExitCountdown4E8E60(questExitCountdownRuntime4E8E60())
				break
			}
		}
	}
}
