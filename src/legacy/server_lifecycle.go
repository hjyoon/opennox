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

const DeadWord = 0xacacacac

func GameModeTimeLimit_40A180(flags noxflags.GameFlag) int {
	return int(gameModeTimeLimit_40A180(int16(flags)))
}
func GameModeRuleIndex_409A70(mode int) int { return int(gameModeRuleIndex_409A70(int16(mode))) }
func Sub_40AA00() int                       { return int(sub40AA00Native()) }
func Sub_40AA20() int                       { return int(sub40AA20Native()) }
func Sub_40AA30(value int) int              { return int(sub40AA30Native(int32(value))) }
func Sub_40AA40() int                       { return int(sub40AA40Native()) }
func Sub_40A770() int                       { return int(sub40A770Native()) }
func Sub_40A6A0(value int)                  { sub40A6A0Native(int32(value)) }
func Sub_40A6B0() int                       { return int(sub40A6B0Native()) }
func Sub_40A1F0(value int)                  { sub40A1F0Native(int32(value)) }
func Sub_40AA70(p *server.Player) int       { return int(sub40AA70Native(unsafe.Pointer(p))) }
func Nox_xxx_playerUnsetStatus_417530(p *server.Player, mask int) {
	playerUnsetNative417530(p, uint32(mask))
}
func Nox_xxx_gameLoopMemDump_413E30() { memDumpNative413E30() }

func ResetImportantPacketQueue_4E4DE0() int  { return int(resetImportantPacketQueue_4E4DE0()) }
func ResetImportantSendCounters_4E4ED0() int { return int(resetImportantSendCounters_4E4ED0()) }
func ResetImportantRateControls_4E4EF0() int { return int(resetImportantRateControls_4E4EF0()) }
func PurgeImportantObjectPackets_4E4F80()    { purgeImportantObjectPackets_4E4F80() }

func Sub_4259C0()                               { privatePlayerRecords4259C0.init() }
func Sub_4259F0()                               { privatePlayerRecords4259C0.freeAll() }
func Nox_xxx_allocPendingOwnsArray_516EE0() int { return bool2int(pendingOwns516EE0.alloc()) }
func Sub_516F10()                               { pendingOwns516EE0.free() }
func Sub_516F30()                               { pendingOwns516EE0.clear() }
func Nox_xxx_j_allocHitArray_511840()           { Nox_xxx_allocHitArray_5486D0() }
func Sub_4161E0()                               { refreshGameSettings_4161E0() }
func Sub_4165F0(from, to int)                   { copyGameSettingsRecord_4165F0(int32(from), int32(to)) }
func Sub_416650() int                           { return int(sub416650Native()) }
func Sub_416690()                               { sub416690Native() }
func Sub_4D15C0()                               { *memmap.PtrUint32(0x5d4594, 1548508) = 0 }
func Sub_4D1610()                               { *memmap.PtrUint32(0x5d4594, 1548528) = 0 }
func Sub_4CFDF0(value int)                      { *memmap.PtrUint32(0x5d4594, 1523072) = uint32(value) }
func Sub_4D7A80()                               { questPlayerStateExpire4D7A80() }
func Sub_4D7B40()                               { questPlayerStateClear4D7B40() }
func Nox_xxx_netReportAllLatency_4D3050() {
	GetServer().S().NetReportAllLatency4D3050(func(ind ntype.PlayerInd) int32 {
		return int32(Sub_554240(ind))
	})
}

func Sub_57B140() bool {
	return pauseFXExpired57B140(&pauseFXStateNative57AF30, PlatformTicks())
}

func Sub_57B0A0() {
	pauseFXFinishCall57B0A0()
}

func Sub_56F1C0() {
	initPlayerProtection()
}

func ClearScriptObjectCache_511E20() {
	clearScriptObjectCache()
}

func Nox_xxx_get_57AF20() int {
	if pauseFXStateNative57AF30.active {
		return 1
	}
	return 0
}

func Nox_xxx_netNeedTimestampStatus_4174F0(pl *server.Player, v int) {
	GetServer().S().NeedPlayerStatus4174F0(pl, uint32(v))
}

func Sub_4DE410(pli ntype.PlayerInd) {
	const syncedClasses = object.ClassImmobile | object.ClassClientPersist
	mask := uint32(1) << pli
	for obj := GetServer().S().Objs.First(); obj != nil; obj = obj.Next() {
		obj.PendingSyncMask |= mask
		requiresSync := obj.Class().HasAny(syncedClasses)
		if !requiresSync {
			obj.KnownPlayerMask &^= mask
		}
		obj.RecipientSyncFlags[pli] &= 0xfff
		if requiresSync {
			for key := uint32(1); key < 1<<16; key <<= 1 {
				if objectHasSyncData(obj, key) {
					obj.RecipientSyncFlags[pli] |= key << 16
				}
			}
		}
	}
}

func Nox_xxx_respawnRemove_4EC6A0(obj *server.Object) {
	server.RespawnRemove4EC6A0(obj, server.RespawnRemoveHooks4EC6A0[
		*server.Object, *respawnRecord4EC5E0, unsafe.Pointer,
	]{
		LoadHead: respawnAddLoadHead4EC5E0,
		LoadObject: func(rec *respawnRecord4EC5E0) *server.Object {
			return rec.Object
		},
		LoadNext: func(rec *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return rec.Next
		},
		LoadPrev: func(rec *respawnRecord4EC5E0) *respawnRecord4EC5E0 {
			return rec.Prev
		},
		StoreHead: respawnAddStoreHead4EC5E0,
		StoreNext: func(rec, next *respawnRecord4EC5E0) {
			rec.Next = next
		},
		StorePrev: func(rec, prev *respawnRecord4EC5E0) {
			rec.Prev = prev
		},
		LoadAllocator: respawnAllocatorLoad4ECA60,
		FreeFirst: func(allocator unsafe.Pointer, rec *respawnRecord4EC5E0) {
			alloc.AsClass(allocator).FreeObjectFirst(unsafe.Pointer(rec))
		},
	})
}

func Nox_xxx_collSysAddCollision_548630(first *server.Object, word uintptr, normal types.Pointf) {
	addGame5Collision(first, word, &normal)
}

func addGame5Collision(first *server.Object, word uintptr, normal *types.Pointf) {
	second := game5CollisionPeer(word)
	hash := first.NetCode
	if second != nil {
		hash += second.NetCode
	}
	bucket := hash % 256
	for it := game5Collisions.buckets[bucket]; it != nil; it = it.bucketNext {
		if it.first == first && it.second == word || uintptr(unsafe.Pointer(it.first)) == word && it.second == uintptr(unsafe.Pointer(first)) {
			return
		}
	}
	hit := (*game5CollisionHit)(alloc.AsClass(game5Collisions.allocator).NewObject())
	if hit == nil {
		return
	}
	hit.first, hit.second = first, word
	hit.normal, hit.bucket = *normal, bucket
	hit.bucketNext, hit.allNext = game5Collisions.buckets[bucket], game5Collisions.head
	if game5Collisions.owners == nil {
		game5Collisions.owners = make(map[*game5CollisionHit][2]*server.Object)
	}
	game5Collisions.owners[hit] = [2]*server.Object{first, second}
	game5Collisions.buckets[bucket], game5Collisions.head = hit, hit
}

func Nox_xxx_allocHitArray_5486D0() {
	if game5Collisions.allocator == nil {
		game5Collisions.allocator = alloc.NewClass("Hit", unsafe.Sizeof(game5CollisionHit{}), 1024).UPtr()
	}
	game5Collisions.buckets = [256]*game5CollisionHit{}
	game5Collisions.head = nil
	clear(game5Collisions.owners)
	alloc.AsClass(game5Collisions.allocator).FreeAllObjects()
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 2490520)), 0x400))
	legacyWords.dword_5d4594_2491544 = 0
}

func Nox_xxx_collide_548740() {
	for hit := game5Collisions.head; hit != nil; hit = hit.allNext {
		first, second := hit.first, game5CollisionPeer(hit.second)
		if hit.second > 6 || hit.second == 0 {
			server.CallObjectCollide(first.Collide, first, second, unsafe.Pointer(&hit.normal))
			if second != nil {
				Nox_xxx_collide_4FDF90(first, second)
			}
		}
		if hit.second == 6 {
			if first.Damage != nil {
				first.CallDamage(nil, nil, 2, object.DamageType(12))
			}
			QueueObjectCollision_537610(first)
		} else if second != nil {
			reverse := types.Ptf(-hit.normal.X, -hit.normal.Y)
			server.CallObjectCollide(second.Collide, second, first, unsafe.Pointer(&reverse))
			Nox_xxx_collide_4FDF90(second, first)
			if first.Flags()&8 != 0 {
				QueueObjectCollision_537610(second)
			} else if second.Flags()&8 != 0 {
				QueueObjectCollision_537610(first)
			}
		}
	}
}

// Only the second word has the historical mixed domain: 0..6 are collision
// tokens and larger values are native object addresses. No pointer is narrowed.
type game5CollisionHit struct {
	bucketNext, allNext *game5CollisionHit
	first               *server.Object
	second              uintptr
	normal              types.Pointf
	bucket              uint32
}

var game5Collisions struct {
	allocator unsafe.Pointer
	buckets   [256]*game5CollisionHit
	head      *game5CollisionHit
	owners    map[*game5CollisionHit][2]*server.Object
}

func game5CollisionPeer(word uintptr) *server.Object {
	if word <= 6 {
		return nil
	}
	return (*server.Object)(alloc.PointerFromNativeWord(word))
}

func Nox_xxx_mapFindCrown_4CFC30() {
	outer := GetServer()
	world := outer.S()
	crownType := memmap.PtrUint32(0x5d4594, 1523076)
	if *crownType == 0 {
		*crownType = uint32(world.Types.IndByID("Crown"))
	}
	for obj := world.Objs.First(); obj != nil; {
		next := obj.Next()
		if uint32(obj.TypeInd) == *crownType {
			outer.DelayedDelete(obj)
			Nox_xxx_respawnRemove_4EC6A0(obj)
		}
		obj = next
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
