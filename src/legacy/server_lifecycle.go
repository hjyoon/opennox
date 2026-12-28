package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverSessionLatchOffset_74E670 = 1548508 // GAME.EXE 0x4D1660 clears this word at session initialization.
)
const DeadWord = 0xacacacac

func GameModeTimeLimitMinutes_40A180(flags noxflags.GameFlag) int {
	return int(gameModeTimeLimitMinutes_40A180(int16(flags)))
}

// GameModeTimeLimitMinutesInWorld_40A180 reads the chosen world's limit byte.
func GameModeTimeLimitMinutesInWorld_40A180(world *server.Server, flags noxflags.GameFlag) int {
	return int(gameModeTimeLimitMinutesInWorld_40A180(world, int16(flags)))
}

func GameModeRuleIndex_409A70(mode int) int { return int(gameModeRuleIndex_409A70(int16(mode))) }
func EliminationGraceElapsed_40AA00() int   { return int(eliminationGraceElapsedNative_40AA00()) }
func EliminationDeathStatusReported_40AA20() int {
	return int(eliminationDeathStatusReportedNative_40AA20())
}
func SetEliminationDeathStatusReported_40AA30(value int) int {
	return int(setEliminationDeathStatusReportedNative_40AA30(int32(value)))
}
func SuddenDeathPlayerThreshold_40AA40() int { return int(suddenDeathPlayerThresholdNative_40AA40()) }
func CountRoundParticipants_40A770() int     { return int(countRoundParticipantsNative_40A770()) }

// CountRoundParticipantsInWorld_40A770 applies the original roster scan to one match.
func CountRoundParticipantsInWorld_40A770(world *server.Server) int {
	if world == nil || world == activeGameSettingsWorld() {
		return CountRoundParticipants_40A770()
	}
	return int(countRoundParticipantsInWorld_40A770(world))
}

func SetLatencyCompensationReportPending_40A6A0(value int) {
	setLatencyCompensationReportPendingNative_40A6A0(int32(value))
}
func LatencyCompensationReportPending_40A6B0() int {
	return int(latencyCompensationReportPendingNative_40A6B0())
}
func SetMatchTimerEnabled_40A1F0(enabled int) {
	setMatchTimerEnabledNative_40A1F0(int32(enabled))
}

// SetMatchTimerEnabledInWorld_40A1F0 stores the timer flag and notifies its peers if hosting.
func SetMatchTimerEnabledInWorld_40A1F0(world *server.Server, enabled int) {
	setMatchTimerEnabledInWorld_40A1F0(world, world == activeGameSettingsWorld(), int32(enabled))
}

func CheckMatchEntryEligibility_40AA70(p *server.Player) int {
	return int(checkMatchEntryEligibilityNative_40AA70(unsafe.Pointer(p)))
}

// CheckMatchEntryEligibilityInWorld_40AA70 checks the player's match settings,
// roster and re-entry rules in the original order.
func CheckMatchEntryEligibilityInWorld_40AA70(world *server.Server, player *server.Player) int {
	if usesSharedMapState(world) {
		return CheckMatchEntryEligibility_40AA70(player)
	}
	return int(checkMatchEntryEligibilityInWorld40AA70(world, unsafe.Pointer(player)))
}

// CheckRoundEntryEligibilityInWorld_40AA70 checks the round-wide entry restrictions.
func CheckRoundEntryEligibilityInWorld_40AA70(world *server.Server) int {
	return CheckMatchEntryEligibilityInWorld_40AA70(world, nil)
}
func Nox_xxx_playerUnsetStatus_417530(p *server.Player, mask int) {
	playerUnsetNative417530(p, uint32(mask))
}

// UnsetPlayerStatusInWorld_417530 applies the status change and any timer restart in the owning match.
func UnsetPlayerStatusInWorld_417530(world *server.Server, player *server.Player, mask int) {
	if usesSharedMapState(world) {
		Nox_xxx_playerUnsetStatus_417530(player, mask)
		return
	}
	world.UnsetPlayerStatus417530(player, uint32(mask), server.PlayerUnsetStatusRuntime417530{
		GameFlags: func() noxflags.GameFlag {
			return GameFlagsInWorld_40A5B0(world)
		},
		AnyPlayers: func() int32 {
			return int32(HasMatchOpponentsInWorld_40A8A0(world))
		},
		MatchTimerEnabled: func() int32 {
			return matchTimerEnabledInWorld_40A220(world)
		},
		GameModeTimeLimitMinutes: func(flags int16) uint8 {
			return gameModeTimeLimitMinutesInWorld_40A180(world, flags)
		},
		ResetMatchTimerDeadline: func() {
			ResetMatchTimerDeadlineFromModeLimitInWorld_40A250(world)
		},
		SetMatchTimerEnabled: func(enabled int32) int32 {
			return setMatchTimerEnabledInWorld_40A1F0(world, false, enabled)
		},
	})
}

func Nox_xxx_gameLoopMemDump_413E30() { memDumpNative413E30() }

func ResetImportantPacketQueue_4E4DE0() int  { return int(resetImportantPacketQueue_4E4DE0()) }
func ResetImportantSendCounters_4E4ED0() int { return int(resetImportantSendCounters_4E4ED0()) }
func ResetImportantRateControls_4E4EF0() int { return int(resetImportantRateControls_4E4EF0()) }
func PurgeImportantObjectPackets_4E4F80()    { purgeImportantObjectPackets_4E4F80() }

func InitPrivatePlayerRecords_4259C0() { privatePlayerRecords4259C0.init() }
func FreePrivatePlayerRecords_4259F0() { privatePlayerRecords4259C0.freeAll() }
func AllocPendingOwnership_516EE0() int {
	return bool2int(mapOwnershipQueueForWorld(nil).Initialize_516EE0())
}
func FreePendingOwnership_516F10()  { mapOwnershipQueueForWorld(nil).Release_516F10() }
func ClearPendingOwnership_516F30() { mapOwnershipQueueForWorld(nil).Clear_516F30() }

func RefreshGameSettings_4161E0() { refreshGameSettings_4161E0() }

// RefreshGameSettingsInWorld_4161E0 rebuilds the requested world's live rule record.
func RefreshGameSettingsInWorld_4161E0(world *server.Server) {
	refreshGameSettingsInWorld_4161E0(world)
}

func CopyGameSettingsRecord_4165F0(sourceIndex, destinationIndex int) {
	copyGameSettingsRecord_4165F0(int32(sourceIndex), int32(destinationIndex))
}

// CopyGameSettingsRecordInWorld_4165F0 copies the original 58-byte packed record.
func CopyGameSettingsRecordInWorld_4165F0(world *server.Server, sourceIndex, destinationIndex int) {
	copyGameSettingsRecordInWorld_4165F0(world, int32(sourceIndex), int32(destinationIndex))
}
func ResetServerSessionLatch_4D15C0() {
	*memmap.PtrUint32(0x5d4594, serverSessionLatchOffset_74E670) = 0
}
func ExpireQuestPlayerState_4D7A80() { questPlayerStateExpire4D7A80() }
func ClearQuestPlayerState_4D7B40()  { questPlayerStateClear4D7B40() }
func Nox_xxx_netReportAllLatency_4D3050() {
	GetServer().S().NetReportAllLatency4D3050(func(ind ntype.PlayerInd) int32 {
		return int32(PlayerLatency_554240(ind))
	})
}

func PauseFXExpired_57B140() bool {
	return pauseFXExpired57B140(&pauseFXStateNative57AF30, PlatformTicks)
}

func FinishPauseFX_57B0A0() {
	pauseFXFinishCall57B0A0()
}

func InitPlayerProtection_56F1C0() {
	initializePlayerProtectionRecords_56F1C0()
}

func ClearScriptObjectCache_511E20() {
	scriptObjectCacheForActiveServer().Clear_511E20()
}

func PauseFXActive_57AF20() int {
	if pauseFXStateNative57AF30.active {
		return 1
	}
	return 0
}

func SetPlayerStatus_4174F0(player *server.Player, statusMask int) {
	GetServer().S().NeedPlayerStatus4174F0(player, uint32(statusMask))
}

// SetPlayerStatusInWorld_4174F0 sends the status update through the owning match.
func SetPlayerStatusInWorld_4174F0(world *server.Server, player *server.Player, statusMask int) {
	if usesSharedMapState(world) {
		SetPlayerStatus_4174F0(player, statusMask)
		return
	}
	world.NeedPlayerStatusWithGameFlags4174F0(player, uint32(statusMask), func() noxflags.GameFlag {
		return GameFlagsInWorld_40A5B0(world)
	})
}

// MarkWorldObjectsForPlayerSync_4DE410 binds the original call to the active server.
func MarkWorldObjectsForPlayerSync_4DE410(recipientIndex ntype.PlayerInd) {
	GetServer().S().MarkWorldObjectsForPlayerSync_4DE410(recipientIndex)
}

// RemoveItemRespawnRecord_4EC6A0 keeps OpenNox's empty-list guard for map
// cleanup. A map loaded while Quest is still active can contain crowns with
// no respawn records.
func RemoveItemRespawnRecord_4EC6A0(worldObject *server.Object) {
	activeItemRespawns().Remove_4EC6A0(worldObject)
}

func (registry *ItemRespawnRegistry) Remove_4EC6A0(worldObject *server.Object) {
	if registry.head_7532AC != nil {
		registry.removeItemRespawnRecordNative_4EC6A0(worldObject)
	}
}

func removeItemRespawnRecordNative_4EC6A0(worldObject *server.Object) {
	activeItemRespawns().removeItemRespawnRecordNative_4EC6A0(worldObject)
}

func (registry *ItemRespawnRegistry) removeItemRespawnRecordNative_4EC6A0(worldObject *server.Object) {
	server.RespawnRemove4EC6A0(worldObject, server.RespawnRemoveHooks4EC6A0[
		*server.Object, *respawnRecord4EC5E0, unsafe.Pointer,
	]{
		LoadHead: func() *respawnRecord4EC5E0 { return registry.head_7532AC },
		LoadObject: func(record *respawnRecord4EC5E0) *server.Object {
			return record.Object
		},
		LoadNext: func(record *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return record.Next
		},
		LoadPrev: func(record *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return record.Prev
		},
		StoreHead: func(rec *respawnRecord4EC5E0) { registry.head_7532AC = rec },
		StoreNext: func(record, nextRecord *respawnRecord4EC5E0) {
			record.Next = nextRecord
		},
		StorePrev: func(record, previousRecord *respawnRecord4EC5E0) {
			record.Prev = previousRecord
		},
		LoadAllocator: func() unsafe.Pointer { return registry.allocator_7532A8 },
		FreeFirst: func(allocator unsafe.Pointer, record *respawnRecord4EC5E0) {
			alloc.AsClass(allocator).FreeObjectFirst(unsafe.Pointer(record))
		},
	})
}

// RemoveMapCrowns_4CFC30 queues crown deletion in GAME.EXE (PE32 offset 0xCFC30).
func RemoveMapCrowns_4CFC30() {
	RemoveMapCrownsInServer_4CFC30(GetServer())
}

func RemoveMapCrownsInServer_4CFC30(services Server) {
	world := services.S()
	respawns := itemRespawnsForServer(services)
	cachedCrownTypeIndex := &world.Map.CrownTypeIndex_748318
	if *cachedCrownTypeIndex == 0 {
		*cachedCrownTypeIndex = uint32(world.Types.IndByID("Crown"))
	}
	for worldObject := world.Objs.First(); worldObject != nil; {
		nextObject := worldObject.Next()
		if uint32(worldObject.TypeInd) == *cachedCrownTypeIndex {
			services.DelayedDelete(worldObject)
			respawns.Remove_4EC6A0(worldObject)
		}
		worldObject = nextObject
	}
}

const (
	questPlayerStateBase4D79C0            = uintptr(0x5D4594)
	questPlayerStateTimestampOffset4D7A60 = 0x750460 - questPlayerStateBase4D79C0
)

func questPlayerStateRuntime4D79C0(world *server.Server) server.QuestPlayerStateRuntime4D79C0 {
	frameCell := func(index int) *uint32 {
		return &world.QuestPlayerReportFrames_750460[index]
	}
	if usesSharedMapState(world) {
		frameCell = func(index int) *uint32 {
			return memmap.PtrUint32(questPlayerStateBase4D79C0, questPlayerStateTimestampOffset4D7A60+4*uintptr(index))
		}
	}
	return server.QuestPlayerStateRuntime4D79C0{
		LoadTimestamp: func(index int) uint32 {
			return *frameCell(index)
		},
		StoreTimestamp: func(index int, value uint32) {
			*frameCell(index) = value
		},
		Notify: world.QuestNotifyPlayer4D9D20,
		Reset: func(unit *server.Object) {
			resetQuestPlayerStatsInWorld_4D6000(world, unit)
		},
	}
}

func questPlayerStateRemove4D79C0(unit *server.Object) int32 {
	return RemoveQuestPlayerStateInWorld_4D79C0(GetServer().S(), unit)
}

// RemoveQuestPlayerStateInWorld_4D79C0 resets the player's Quest reports in
// the match handling the transition.
func RemoveQuestPlayerStateInWorld_4D79C0(world *server.Server, unit *server.Object) int32 {
	return world.QuestPlayerStateRemove4D79C0(unit, questPlayerStateRuntime4D79C0(world))
}

func questPlayerStateMark4D7A60(index int) int32 {
	return markQuestPlayerStateInWorld4D7A60(GetServer().S(), index)
}

func markQuestPlayerStateInWorld4D7A60(world *server.Server, index int) int32 {
	return world.QuestPlayerStateMark4D7A60(index, questPlayerStateRuntime4D79C0(world))
}

func questPlayerStateExpire4D7A80() int32 {
	return ExpireQuestPlayerStateInWorld_4D7A80(GetServer().S())
}

// ExpireQuestPlayerStateInWorld_4D7A80 expires report slots in the ticking match.
func ExpireQuestPlayerStateInWorld_4D7A80(world *server.Server) int32 {
	return world.QuestPlayerStateExpire4D7A80(questPlayerStateRuntime4D79C0(world))
}

func questPlayerStateClear4D7B40() int32 {
	return ClearQuestPlayerStateInWorld_4D7B40(GetServer().S())
}

// ClearQuestPlayerStateInWorld_4D7B40 clears report timestamps as the match starts.
func ClearQuestPlayerStateInWorld_4D7B40(world *server.Server) int32 {
	return world.QuestPlayerStateClear4D7B40(questPlayerStateRuntime4D79C0(world))
}
