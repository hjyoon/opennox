package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func resetRoundPlayers() int32 {
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.PlayerUnit == nil {
			continue
		}
		setImportantRecipientMaskC(importantRecipientMaskC() &^ (1 << (uint8(player.PlayerInd) & 31)))
		player.JoinPhase = server.PlayerJoinPending
		playerMakeDefItemsCall4EF7D0(player.PlayerUnit, 1, 0)
		player.DeathCount = 0
		player.Score = 0
	}
	world.MapSend.ClearMapTransferCache_51A100()
	noxflags.UnsetGame(noxflags.GameInitialMapLoaded)
	BroadcastGameSettings_4DEF00()
	setServerSettingsDirty_5D5360(0)
	return 1
}

// BroadcastGameSettings_4DEF00 queues both game settings packets for remote
// players. GAME.EXE PE32 file offset 0xDEF00.
func BroadcastGameSettings_4DEF00() int32 {
	settings := (*server.Settings2)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	serverFrame := gameFrameHook()
	gameFlags := uint32(noxflags.GetGame())
	ruleFlags := uint32(serverRuleFlags_409E60())
	playerLimit := byte(serverPlayerLimit_409FA0())
	primary := server.GameSettingsPacket(serverFrame, legacyProtocolVersion, gameFlags, ruleFlags, playerLimit,
		byte(gameModeScoreLimit_40A020(int16(settings.GameFlags))), gameModeTimeLimitMinutes_40A180(int16(settings.GameFlags)))
	serverName := alloc.GoStringS(memmap.Slice(0x5D4594, serverNameOffset_5D4AC0)[:serverNameBufferBytes_40A487])
	details := server.GameSettingsDetailsPacket(serverName, settings)
	if matchTimerEnabledNative_40A220() != 0 && (GetServer().MatchCountdownOverrideActive_40A300() || gameModeTimeLimitMinutes_40A180(int16(settings.GameFlags)) != 0) {
		binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], uint32(matchTimerRemainingMillisNative_40A230()))
	}
	const remoteRecipients = int32(server.ImportantExcludeRecipient | server.HostPlayerIndex)
	enqueueImportantPacket_4E5030(remoteRecipients, unsafe.Pointer(&primary[0]), int32(len(primary)), nil, 0, server.ImportantPacketSequenced)
	return enqueueImportantPacket_4E5030(remoteRecipients, unsafe.Pointer(&details[0]), int32(len(details)), nil, 0, server.ImportantPacketSequenced)
}

func Nox_xxx_servResetPlayers_4D23C0() {
	resetRoundPlayers()
}

func Nox_xxx_netGameSettings_4DEF00() {
	BroadcastGameSettings_4DEF00()
}

func PendingMapStem_409B80() string {
	return alloc.GoString((*byte)(pendingMapStemPointer_409B80()))
}

func ResetMatchTimerDeadlineFromModeLimit_40A250() {
	resetMatchTimerDeadlineFromModeLimitNative_40A250()
}

func ResetSuddenDeath_40A970() {
	resetSuddenDeathNative40A970()
}
func Nox_xxx_math_509ED0(pos types.Pointf) int {
	return int(server.DirFromVec(pos))
}

// GAME.EXE 00435575 stores the two timer words read by the round-end overlay.
const RoundEndDisplayStartTicksOffset_69A918 = 0x69A918 - 0x5D4594

func resetRoundEndDisplayTimer_435570() uint64 {
	ticks := uint64(uint32(PlatformTicks()))
	*memmap.PtrUint64(0x5D4594, RoundEndDisplayStartTicksOffset_69A918) = ticks
	return ticks
}

func ResetRoundEndDisplayTimer_435570() {
	resetRoundEndDisplayTimer_435570()
}
func ResetPlayersForMapChange_4D22B0() {
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		unit := player.PlayerUnit
		if unit == nil {
			continue
		}
		update := (*server.PlayerUpdateData)(unit.UpdateData)
		if update.TradeSession != nil {
			Nox_xxx_shopCancelSession_510DC0(update.TradeSession)
		}
		update.TradeSession = nil
		players.Control.Player(int(player.PlayerInd)).Reset()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			player.StoreQuestStageSecrets()
		}
		if !Nox_xxx_playerSetState_4FA020(player.PlayerUnit, server.PlayerStateIdle) ||
			!noxflags.HasGame(noxflags.GameModeCoopTeam) {
			player.DefaultItemsInitialized = 0
			keepItems := (uint32(questDefaultItemsReady4CFE00()) >> 1) & 1
			restoreStats := !RestoreSoloMapPending_4DB240()
			playerMakeDefItemsCall4EF7D0(player.PlayerUnit, int32(bool2int(restoreStats)), int32(keepItems))
		}
		if player.StatusFlags&server.PlayerStatusEliminated != 0 {
			LeaveObserverMode_4E6AA0(player)
			Nox_xxx_playerCameraUnlock_4E6040(player.PlayerUnit)
		}
		unit = player.PlayerUnit
		unit.StateFrame = gameFrameHook()
	}
}

func SetQuestJournalMapName_500510(mapName string) {
	slot := memmap.Slice(questJournalMemoryBase5009B0, questJournalMapNameOffset5009B0)
	slot = slot[:questJournalScratchOffset5009B0-questJournalMapNameOffset5009B0]
	alloc.StrCopy(slot, mapName)
}
