package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverSessionLatchOffset_74E670    = 1548508 // GAME.EXE 0x4D1660 clears this word at session initialization.
	questDefaultItemFlagsOffset_748314 = 1523072 // GAME.EXE 0x4CFDF4 stores the default item flags.
	crownTypeIndexOffset_748318        = 0x748318 - 0x5D4594
	ScavengerTreasureGoalOffset_74E684 = 1548528             // GAME.EXE 0x4D1600 reads the configured treasure goal.
	collisionBucketsOffset_83462C      = 0x83462C - 0x5D4594 // GAME.EXE 005486D0 initializes the PE32 collision buckets.
)
const DeadWord = 0xacacacac

func GameModeTimeLimitMinutes_40A180(flags noxflags.GameFlag) int {
	return int(gameModeTimeLimitMinutes_40A180(int16(flags)))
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
func SetLatencyCompensationReportPending_40A6A0(value int) {
	setLatencyCompensationReportPendingNative_40A6A0(int32(value))
}
func LatencyCompensationReportPending_40A6B0() int {
	return int(latencyCompensationReportPendingNative_40A6B0())
}
func SetMatchTimerEnabled_40A1F0(enabled int) {
	setMatchTimerEnabledNative_40A1F0(int32(enabled))
}
func CheckMatchEntryEligibility_40AA70(p *server.Player) int {
	return int(checkMatchEntryEligibilityNative_40AA70(unsafe.Pointer(p)))
}
func Nox_xxx_playerUnsetStatus_417530(p *server.Player, mask int) {
	playerUnsetNative417530(p, uint32(mask))
}
func Nox_xxx_gameLoopMemDump_413E30() { memDumpNative413E30() }

func ResetImportantPacketQueue_4E4DE0() int  { return int(resetImportantPacketQueue_4E4DE0()) }
func ResetImportantSendCounters_4E4ED0() int { return int(resetImportantSendCounters_4E4ED0()) }
func ResetImportantRateControls_4E4EF0() int { return int(resetImportantRateControls_4E4EF0()) }
func PurgeImportantObjectPackets_4E4F80()    { purgeImportantObjectPackets_4E4F80() }

func InitPrivatePlayerRecords_4259C0() { privatePlayerRecords4259C0.init() }
func FreePrivatePlayerRecords_4259F0() { privatePlayerRecords4259C0.freeAll() }
func AllocPendingOwnership_516EE0() int {
	return bool2int(pendingMapOwnership_81B17C.initialize_516EE0())
}
func FreePendingOwnership_516F10()  { pendingMapOwnership_81B17C.release_516F10() }
func ClearPendingOwnership_516F30() { pendingMapOwnership_81B17C.clear_516F30() }

// ResetMapCollisionHits_511840 resets the collision pool. GAME.EXE tail-jumps
// to that reset from PE32 file offset 0x111840.
func ResetMapCollisionHits_511840() { Nox_xxx_allocHitArray_5486D0() }

// Deprecated: Use ResetMapCollisionHits_511840.
func Nox_xxx_j_allocHitArray_511840() { ResetMapCollisionHits_511840() }

func RefreshGameSettings_4161E0() { refreshGameSettings_4161E0() }
func CopyGameSettingsRecord_4165F0(sourceIndex, destinationIndex int) {
	copyGameSettingsRecord_4165F0(int32(sourceIndex), int32(destinationIndex))
}
func WOLGameListingUpdatePending_416650() int { return int(wolGameListingUpdatePending_416650()) }
func ResetServerSessionLatch_4D15C0() {
	*memmap.PtrUint32(0x5d4594, serverSessionLatchOffset_74E670) = 0
}
func ResetScavengerTreasureGoal_4D1610() {
	*memmap.PtrUint32(0x5d4594, ScavengerTreasureGoalOffset_74E684) = 0
}
func SetQuestDefaultItemFlags_4CFDF0(flags int) {
	*memmap.PtrUint32(0x5d4594, questDefaultItemFlagsOffset_748314) = uint32(flags)
}
func ExpireQuestPlayerState_4D7A80() { questPlayerStateExpire4D7A80() }
func ClearQuestPlayerState_4D7B40()  { questPlayerStateClear4D7B40() }
func Nox_xxx_netReportAllLatency_4D3050() {
	GetServer().S().NetReportAllLatency4D3050(func(ind ntype.PlayerInd) int32 {
		return int32(PlayerLatency_554240(ind))
	})
}

func PauseFXExpired_57B140() bool {
	return pauseFXExpired57B140(&pauseFXStateNative57AF30, PlatformTicks())
}

func FinishPauseFX_57B0A0() {
	pauseFXFinishCall57B0A0()
}

func InitPlayerProtection_56F1C0() {
	initPlayerProtection()
}

func ClearScriptObjectCache_511E20() {
	clearScriptObjectCache_511E20()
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

// MarkWorldObjectsForPlayerSync_4DE410 prepares one recipient's world state
// after a map transfer. GAME.EXE at PE32 file offset 0xDE410 retains baseline
// flags, then checks all sixteen pending field positions for map objects.
func MarkWorldObjectsForPlayerSync_4DE410(recipientIndex ntype.PlayerInd) {
	const fieldProbeLimit = 1 << 16
	recipientBit := uint32(1) << recipientIndex
	for worldObject := GetServer().S().Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		worldObject.PendingSyncMask |= recipientBit
		if !worldObject.Class().HasAny(server.ObjectMapSyncClasses) {
			worldObject.KnownPlayerMask &^= recipientBit
		}
		worldObject.RecipientSyncFlags[recipientIndex] &= server.ObjectSyncBaselineMask
		if worldObject.Class().HasAny(server.ObjectMapSyncClasses) {
			for fieldMask := uint32(1); fieldMask < fieldProbeLimit; fieldMask <<= 1 {
				if objectHasSyncData(worldObject, fieldMask) {
					worldObject.RecipientSyncFlags[recipientIndex] |= fieldMask << server.ObjectSyncPendingShift
				}
			}
		}
	}
}

// RemoveItemRespawnRecord_4EC6A0 keeps OpenNox's empty-list guard for map
// cleanup. A map loaded while Quest is still active can contain crowns with
// no respawn records.
func RemoveItemRespawnRecord_4EC6A0(worldObject *server.Object) {
	if loadItemRespawnHead_7532AC() != nil {
		removeItemRespawnRecordNative_4EC6A0(worldObject)
	}
}

func removeItemRespawnRecordNative_4EC6A0(worldObject *server.Object) {
	server.RespawnRemove4EC6A0(worldObject, server.RespawnRemoveHooks4EC6A0[
		*server.Object, *respawnRecord4EC5E0, unsafe.Pointer,
	]{
		LoadHead: loadItemRespawnHead_7532AC,
		LoadObject: func(record *respawnRecord4EC5E0) *server.Object {
			return record.Object
		},
		LoadNext: func(record *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return record.Next
		},
		LoadPrev: func(record *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return record.Prev
		},
		StoreHead: storeItemRespawnHead_7532AC,
		StoreNext: func(record, nextRecord *respawnRecord4EC5E0) {
			record.Next = nextRecord
		},
		StorePrev: func(record, previousRecord *respawnRecord4EC5E0) {
			record.Prev = previousRecord
		},
		LoadAllocator: respawnAllocatorLoad4ECA60,
		FreeFirst: func(allocator unsafe.Pointer, record *respawnRecord4EC5E0) {
			alloc.AsClass(allocator).FreeObjectFirst(unsafe.Pointer(record))
		},
	})
}

func Nox_xxx_collSysAddCollision_548630(first *server.Object, word uintptr, normal types.Pointf) {
	addCollisionFromABI_548630(first, word, &normal)
}

type collisionContactKind uint32

const (
	collisionWallContact collisionContactKind = 0 // GAME.EXE 0054875D allows a nil peer through the first callback.
	collisionLavaContact collisionContactKind = 6 // GAME.EXE 0054878A dispatches the lava hit.
)

func addCollisionFromABI_548630(first *server.Object, word uintptr, normal *types.Pointf) {
	if word <= uintptr(collisionLavaContact) {
		addCollisionRecord_548630(first, nil, collisionContactKind(word), normal)
		return
	}
	peer := (*server.Object)(alloc.PointerFromNativeWord(word))
	addCollisionRecord_548630(first, peer, collisionWallContact, normal)
}

// addCollisionRecord_548630 preserves the unordered pair check and prepends to
// both lists. GAME.EXE 00548630 (PE32 0x148630).
func addCollisionRecord_548630(first, peer *server.Object, kind collisionContactKind, normal *types.Pointf) {
	hash := first.NetCode
	if peer != nil {
		hash += peer.NetCode
	}
	bucket := hash % 256
	for record := game5Collisions.buckets[bucket]; record != nil; record = record.bucketNext {
		if record.first == first && record.peer == peer && record.kind == kind ||
			peer != nil && record.first == peer && record.peer == first {
			return
		}
	}
	hit := (*collisionRecord)(alloc.AsClass(game5Collisions.allocator).NewObject())
	if hit == nil {
		return
	}
	hit.first, hit.peer, hit.kind = first, peer, kind
	hit.normal = *normal
	hit.bucketNext, hit.allNext = game5Collisions.buckets[bucket], game5Collisions.head
	if game5Collisions.owners == nil {
		game5Collisions.owners = make(map[*collisionRecord][2]*server.Object)
	}
	game5Collisions.owners[hit] = [2]*server.Object{first, peer}
	game5Collisions.buckets[bucket], game5Collisions.head = hit, hit
}

func Nox_xxx_allocHitArray_5486D0() {
	if game5Collisions.allocator == nil {
		game5Collisions.allocator = alloc.NewClass("Hit", unsafe.Sizeof(collisionRecord{}), 1024).UPtr()
	}
	game5Collisions.buckets = [256]*collisionRecord{}
	game5Collisions.head = nil
	clear(game5Collisions.owners)
	alloc.AsClass(game5Collisions.allocator).FreeAllObjects()
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, collisionBucketsOffset_83462C)), 0x400))
	legacyWords.collisionRecordHeadPE32_834A2C = 0
}

func Nox_xxx_collide_548740() {
	for hit := game5Collisions.head; hit != nil; hit = hit.allNext {
		if hit.peer != nil || hit.kind == collisionWallContact {
			server.CallObjectCollide(hit.first.Collide, hit.first, hit.peer, unsafe.Pointer(&hit.normal))
			// GAME.EXE 00548770 and 0054877B read the pair after the callback.
			if hit.peer != nil {
				Nox_xxx_collide_4FDF90(hit.first, hit.peer)
			}
		}
		if hit.peer == nil && hit.kind == collisionLavaContact {
			if hit.first.Damage != nil {
				hit.first.CallDamage(nil, nil, 2, object.DamageLava)
			}
			QueueObjectCollision_537610(hit.first)
		} else if hit.peer != nil {
			reverse := types.Ptf(-hit.normal.X, -hit.normal.Y)
			server.CallObjectCollide(hit.peer.Collide, hit.peer, hit.first, unsafe.Pointer(&reverse))
			// 005487D8 reloads the pair for enchantment; 005487E5 and
			// 005487F6 reload it for the wake checks after enchantment.
			Nox_xxx_collide_4FDF90(hit.peer, hit.first)
			if hit.first.Flags().Has(object.FlagAllowOverlap) {
				QueueObjectCollision_537610(hit.peer)
			} else if hit.peer.Flags().Has(object.FlagAllowOverlap) {
				QueueObjectCollision_537610(hit.first)
			}
		}
	}
}

type collisionRecord struct {
	bucketNext, allNext *collisionRecord
	first               *server.Object
	peer                *server.Object // Object arm of the original PE32 record word at +0x0C.
	normal              types.Pointf
	kind                collisionContactKind // Contact kind when the peer is nil.
}

var game5Collisions struct {
	allocator unsafe.Pointer
	buckets   [256]*collisionRecord
	head      *collisionRecord
	owners    map[*collisionRecord][2]*server.Object // Keep the pair live while the records are in foreign memory.
}

// RemoveMapCrowns_4CFC30 queues crown deletion in GAME.EXE (PE32 offset 0xCFC30).
func RemoveMapCrowns_4CFC30() {
	services := GetServer()
	world := services.S()
	cachedCrownTypeIndex := memmap.PtrUint32(0x5D4594, crownTypeIndexOffset_748318)
	if *cachedCrownTypeIndex == 0 {
		*cachedCrownTypeIndex = uint32(world.Types.IndByID("Crown"))
	}
	for worldObject := world.Objs.First(); worldObject != nil; {
		nextObject := worldObject.Next()
		if uint32(worldObject.TypeInd) == *cachedCrownTypeIndex {
			services.DelayedDelete(worldObject)
			RemoveItemRespawnRecord_4EC6A0(worldObject)
		}
		worldObject = nextObject
	}
}

const (
	questPlayerStateBase4D79C0            = uintptr(0x5D4594)
	questPlayerStateTimestampOffset4D7A60 = uintptr(1556172)
)

func questPlayerStateRuntime4D79C0() server.QuestPlayerStateRuntime4D79C0 {
	s := GetServer().S()
	return server.QuestPlayerStateRuntime4D79C0{
		LoadTimestamp: func(index int) uint32 {
			return memmap.Uint32(
				questPlayerStateBase4D79C0,
				questPlayerStateTimestampOffset4D7A60+4*uintptr(index),
			)
		},
		StoreTimestamp: func(index int, value uint32) {
			*memmap.PtrUint32(
				questPlayerStateBase4D79C0,
				questPlayerStateTimestampOffset4D7A60+4*uintptr(index),
			) = value
		},
		Notify: s.QuestNotifyPlayer4D9D20,
		Reset:  ResetQuestPlayerStats_4D6000,
	}
}

func questPlayerStateRemove4D79C0(unit *server.Object) int32 {
	s := GetServer().S()
	return s.QuestPlayerStateRemove4D79C0(unit, questPlayerStateRuntime4D79C0())
}

func questPlayerStateMark4D7A60(index int) int32 {
	s := GetServer().S()
	return s.QuestPlayerStateMark4D7A60(index, questPlayerStateRuntime4D79C0())
}

func questPlayerStateExpire4D7A80() int32 {
	s := GetServer().S()
	return s.QuestPlayerStateExpire4D7A80(questPlayerStateRuntime4D79C0())
}

func questPlayerStateClear4D7B40() int32 {
	s := GetServer().S()
	return s.QuestPlayerStateClear4D7B40(questPlayerStateRuntime4D79C0())
}
