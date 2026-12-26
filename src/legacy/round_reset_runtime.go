package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// ResetPlayersAtRoundExit_4D23C0 resets populated slots and publishes the
// changed settings. GAME.EXE PE32 file offset 0xD23C0.
func ResetPlayersAtRoundExit_4D23C0() int32 {
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.PlayerUnit == nil {
			continue
		}
		recipientBit := uint32(1) << (player.PlayerInd & 31)
		setImportantRecipientMaskC(importantRecipientMaskC() &^ recipientBit)
		playerUnit := player.PlayerUnit
		player.JoinPhase = server.PlayerJoinPending
		MakePlayerDefaultItems_4EF7D0(playerUnit, 1, 0)
		player.DeathCount = 0
		player.Score = 0
	}
	world.MapSend.ClearMapTransferCache_51A100()
	noxflags.UnsetGame(noxflags.GameInitialMapLoaded)
	BroadcastGameSettings_4DEF00()
	ClearServerSettingsDirtyInWorld_40A690(world)
	return 1
}

// BroadcastGameSettings_4DEF00 queues both game settings packets for remote
// players. GAME.EXE PE32 file offset 0xDEF00.
func BroadcastGameSettings_4DEF00() int32 {
	return importantQueue.BroadcastGameSettings_4DEF00(func() bool {
		return GetServer().MatchCountdownOverrideActive_40A300()
	})
}

func (q *ImportantPacketQueue) BroadcastGameSettings_4DEF00(countdownOverridden func() bool) int32 {
	world := q.world
	if world == nil {
		world = activeGameSettingsWorld()
	}
	settings := GameSettingsRecordInWorld_416590(world, server.GameSettingsLiveRecordIndex)
	serverFrame := q.frame()
	gameFlags := uint32(GameFlagsInWorld_40A5B0(world))
	ruleFlags := ServerRuleFlagsInWorld_409E60(world)
	playerLimit := byte(ServerPlayerLimitInWorld_409FA0(world))
	primary := server.GameSettingsPacket(serverFrame, legacyProtocolVersion, gameFlags, ruleFlags, playerLimit,
		byte(gameModeScoreLimitInWorld_40A020(world, int16(settings.GameFlags))), gameModeTimeLimitMinutesInWorld_40A180(world, int16(settings.GameFlags)))
	serverName := alloc.GoStringS(serverNameBufferInWorld_5D4AC0(world)[:])
	details := server.GameSettingsDetailsPacket(serverName, settings)
	if matchTimerEnabledInWorld_40A220(world) != 0 && (countdownOverridden() || gameModeTimeLimitMinutesInWorld_40A180(world, int16(settings.GameFlags)) != 0) {
		binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], uint32(MatchTimerRemainingMillisInWorld_40A230(world)))
	}
	const remoteRecipients = int32(server.ImportantExcludeRecipient | server.HostPlayerIndex)
	q.enqueueImportantPacket_4E5030(remoteRecipients, primary[:], nil, 0, server.ImportantPacketSequenced)
	return q.enqueueImportantPacket_4E5030(remoteRecipients, details[:], nil, 0, server.ImportantPacketSequenced)
}

// Deprecated: Use ResetPlayersAtRoundExit_4D23C0.
func Nox_xxx_servResetPlayers_4D23C0() {
	ResetPlayersAtRoundExit_4D23C0()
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

// ResetMatchTimerDeadlineFromModeLimitInWorld_40A250 resets the given world's deadline.
func ResetMatchTimerDeadlineFromModeLimitInWorld_40A250(world *server.Server) {
	resetMatchTimerDeadlineFromModeLimitInWorld_40A250(world)
}

func ResetSuddenDeath_40A970() {
	resetSuddenDeathNative40A970()
}
func Nox_xxx_math_509ED0(pos types.Pointf) int {
	return int(server.DirFromVec(pos))
}

// GAME.EXE 00435575 and 0043557A store the two clock words read by the round-end overlay.
const RoundEndDisplayStartTicksOffset_69A918 = 0x69A918 - 0x5D4594

func resetRoundEndDisplayTimer_435570() uint64 {
	ticks := PlatformTicks()
	*memmap.PtrUint64(0x5D4594, RoundEndDisplayStartTicksOffset_69A918) = ticks
	return ticks
}

// ResetRoundEndDisplayTimer_435570 records the start of the round result.
// GAME.EXE PE32 file offset 0x35570.
func ResetRoundEndDisplayTimer_435570() {
	resetRoundEndDisplayTimer_435570()
}

// ResetPlayersForMapChange_4D22B0 applies the per-player map handoff.
// GAME.EXE PE32 file offset 0xD22B0.
func ResetPlayersForMapChange_4D22B0() {
	ResetPlayersForMapChangeInWorld_4D22B0(GetServer().S(), PlayerMapChangeRuntime4D22B0{
		CancelTrade:      CancelTradeSession_510DC0,
		SetPlayerState:   Nox_xxx_playerSetState_4FA020,
		MakeDefaultItems: MakePlayerDefaultItems_4EF7D0,
		LeaveObserver:    LeaveObserverMode_4E6AA0,
		Frame:            gameFrameHook,
	})
}

type PlayerMapChangeRuntime4D22B0 struct {
	CancelTrade      func(*server.TradeSession)
	SetPlayerState   func(*server.Object, server.PlayerState) bool
	MakeDefaultItems func(*server.Object, int32, int32) uint8
	LeaveObserver    func(*server.Player)
	Frame            func() uint32
}

func ResetPlayersForMapChangeInWorld_4D22B0(world *server.Server, rt PlayerMapChangeRuntime4D22B0) {
	players := &world.Players
	for player := players.First(); player != nil; player = players.Next(player) {
		entryUnit := player.PlayerUnit
		if entryUnit == nil {
			continue
		}
		// Cancellation can change the live unit. 004D22ED clears the entry
		// record, and 004D2322 reloads PlayerUnit for the state transition.
		entryUpdate := (*server.PlayerUpdateData)(entryUnit.UpdateData)
		if session := entryUpdate.TradeSession; session != nil {
			rt.CancelTrade(session)
		}
		entryUpdate.TradeSession = nil
		players.Control.Player(player.Index()).Reset()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			player.StoreQuestStageSecrets()
		}
		if !rt.SetPlayerState(player.PlayerUnit, server.PlayerStateIdle) ||
			!noxflags.HasGame(noxflags.GameModeCoopTeam) {
			player.DefaultItemsInitialized = 0
			const preserveInventoryFlag = 0x2
			keepItems := QuestDefaultItemFlagsInWorld_4CFE00(world)&preserveInventoryFlag != 0
			restoreStats := SoloMapRestoreInWorld(world).Pending_751F44 == 0
			rt.MakeDefaultItems(player.PlayerUnit, int32(bool2int(restoreStats)), int32(bool2int(keepItems)))
		}
		if player.StatusFlags&server.PlayerStatusEliminated != 0 {
			rt.LeaveObserver(player)
			Nox_xxx_playerCameraUnlock_4E6040(player.PlayerUnit)
		}
		finalUnit := player.PlayerUnit
		finalUnit.StateFrame = rt.Frame()
	}
}

func SetQuestJournalMapName_500510(mapName string) {
	slot := memmap.Slice(questJournalMemoryBase5009B0, questJournalMapNameOffset5009B0)
	slot = slot[:questJournalScratchOffset5009B0-questJournalMapNameOffset5009B0]
	alloc.StrCopy(slot, mapName)
}
