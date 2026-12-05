package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_playerForceDisconnect_4DE7C0(index ntype.PlayerInd) {
	disconnectPlayer4DE7C0(int32(index))
}

func disconnectPlayer4DE7C0(index int32) {
	outer := GetServer()
	world := outer.S()
	player := world.Players.ByInd(ntype.PlayerInd(index))
	outer.Nox_script_event_playerLeave(player)
	revokeRemoteConsoleAccess_4D1250(index)
	if player.PrivateTeamID != 0 {
		if record := privatePlayerRecords4259C0.find(int32(player.PrivateTeamID)); record != nil {
			privatePlayerRecords4259C0.removeChild(record, index)
		}
	}

	update := player.PlayerUnit.UpdateDataPlayer()
	if update.TradeSession != nil {
		Nox_xxx_shopCancelSession_510DC0(update.TradeSession)
	}
	update.TradeSession = nil
	ReleaseCachedQuestShopSession_510E20(int(player.Index()))
	ClearMagicWallRecipientBits_4FF990(uint32(1) << (player.PlayerInd & 31))
	if disconnectDedicatedBuild || !noxflags.HasGame(noxflags.GameClient) {
		clear(unsafe.Slice(&player.Active, 4))
	}
	clearDisconnectedPlayerProtection4DE7C0(player)

	packet := [3]byte{byte(netmsg.MSG_PLAYER_QUIT)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(world.GetUnitNetCode(player.PlayerUnit)))
	enqueueImportantPacket_4E5030(index|server.ImportantExcludeRecipient, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 0, server.ImportantPacketUnsequenced)
	outer.DelayedDelete(player.PlayerUnit)
	player.PlayerUnit = nil
	clearDisconnectedPeerState4DE7C0(world, int(index))

	if hasMatchOpponentsNative40A8A0() != 0 {
		if noxflags.HasGame(noxflags.GameModeElimination) && int32(ShutdownRequested_446180()) == 0 && countRoundParticipantsNative_40A770() == 1 {
			deathmatchLowScoreWinnerCall5095E0()
		}
	} else {
		setMatchTimerStateNative_40A1F0(0)
		resetPlayerScoresNative416E50(1)
		world.ResetTeamScores_417D00()
		resetSuddenDeathNative40A970()
	}
	clearImportantPacketRecipient_4E55F0(uint8(index))
	resetImportantPlayerRate_4E4F40(index)
	resetImportantPlayerCounter_4E4F30(index)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		resumeQuestAfterDisconnect4DE7C0(world)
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

func clearDisconnectedPeerState4DE7C0(world *server.Server, index int) {
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		data := unit.UpdateDataPlayer()
		data.RespawnMarkers[index] = 0
		data.QuestPlayerState[index] = 0
		data.QuestPlayerFlagsA[index] = 0
		data.QuestPlayerFlagsB[index] = 0
	}
}

func resumeQuestAfterDisconnect4DE7C0(world *server.Server) {
	switch {
	case world.QuestAllPlayersExited4E9010() == 1:
		GetServer().SwitchMap(GoStringP(memmap.PtrOff(0x5D4594, questTransitionMapFilenameOffset_7531F8)))
	case questMaybeWarp4E8F60(world) != 0:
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
