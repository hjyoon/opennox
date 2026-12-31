package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

const monsterRecognizeSoundOffset_5288B0 = 0x44 // RECOGNIZE_SOUND in the sound-set field table at 00596CC0.

// removeMonsterSightTarget_528560 dispatches the loss before compacting the list
// as in GAME.EXE 00528560 (PE32 file offset 0x128560).
func removeMonsterSightTarget_528560(monster *server.Object, targetIndex int) bool {
	if monster == nil || !monster.Class().Has(object.ClassMonster) {
		return false
	}
	update := monster.UpdateDataMonster()
	if targetIndex < 0 || targetIndex >= update.SightTargetCount_528560() {
		return false
	}
	target := update.SightTargets[targetIndex]
	if target != nil {
		if noxflags.HasEngine(noxflags.EngineShowAI) {
			ai.Log.Printf("%d: Lost sight of type %d(#%d)\n", GetServer().S().Frame(), target.TypeInd, target.NetCode)
		}
		GetServer().NoxScriptC().ScriptCallback(&update.ScriptLostEnemy, target, monster, server.NoxEventMonsterLostEnemy)
	}
	_, removed := update.RemoveSightTargetAt_528560(targetIndex)
	return removed
}

// addMonsterSightTarget_5287B0 records a visible unit, evicts the farthest
// target when needed, and dispatches the sighted callback. GAME.EXE 005287B0
// has PE32 file offset 0x1287B0.
func addMonsterSightTarget_5287B0(monster, target *server.Object) {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	update := monster.UpdateDataMonster()
	if update.SightTargetCount_528560() == len(update.SightTargets) {
		targetIndex := update.SightTargetReplacementIndex_5287B0(monster.WorldPosition, target.WorldPosition)
		if targetIndex < 0 {
			return
		}
		forgetMonsterSightTarget_528910(monster, update.SightTargets[targetIndex])
	}
	if !update.AppendSightTarget_5287B0(target) {
		return
	}

	world := GetServer().S()
	announceMonsterSightTarget_528876(world, monster, target, update)
	GetServer().NoxScriptC().ScriptCallback(&update.ScriptEnemySighted, target, monster, server.NoxEventMonsterSeeEnemy)
}

func announceMonsterSightTarget_528876(world *server.Server, monster, target *server.Object, update *server.MonsterUpdateData) {
	if world.Frame() <= update.NextEnemySightSoundFrame || !world.IsEnemyTo(monster, target) ||
		(world.IsZombie(monster) && monster.Flags().Has(object.FlagDead)) {
		return
	}
	// 00424300 reads the live sound set after any eviction callback.
	if id, ok := monsterRecognizeSound(monster); ok && id != 0 {
		world.Audio.EventObj(id, monster, 0, 0)
	}
	tickRate := world.TickRate()
	delay := uint32(world.Rand.Logic.IntClamp(int(2*tickRate), int(4*tickRate)))
	update.NextEnemySightSoundFrame = world.Frame() + delay // GAME.EXE 005288E1.
}

func monsterRecognizeSound(monster *server.Object) (sound.ID, bool) {
	data := Nox_xxx_monsterGetSoundSet_424300(monster)
	if data == nil {
		return 0, false
	}
	return sound.ID(*(*int32)(unsafe.Add(data, monsterRecognizeSoundOffset_5288B0))), true
}

// This independent report uses event 12 even when there is no sound set.
// Event 14 and the cooldown belong to the normal sight-list insertion path.
func notifyMonsterEnemySighted_533030(monster, target *server.Object,
	audio func(sound.ID, server.Obj, int, uint32),
	script func(*server.ScriptCallback, *server.Object, *server.Object, server.ScriptEventType) unsafe.Pointer,
) unsafe.Pointer {
	update := monster.UpdateDataMonster()
	if id, ok := monsterRecognizeSound(monster); ok {
		audio(id, monster, 0, 0)
	}
	return script(&update.ScriptEnemySighted, target, monster, server.NoxEventMonsterReportEnemySighted_533030)
}

// considerMonsterSightCandidate_5286D0 is the circle callback in GAME.EXE
// 005286D0 (PE32 file offset 0x1286D0).
func considerMonsterSightCandidate_5286D0(candidate, monster *server.Object) {
	if candidate == nil || monster == nil || candidate == monster || !monster.Class().Has(object.ClassMonster) {
		return
	}
	if !candidate.Class().HasAny(object.ClassMonster|object.ClassPlayer) || candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
		return
	}
	update := monster.UpdateDataMonster()
	world := GetServer().S()
	if !update.StatusFlags.Has(object.MonStatusCanSeeFriends) && !world.IsEnemyTo(monster, candidate) {
		return
	}
	if update.HasSightTarget_528950(candidate) {
		return
	}
	if !update.StatusFlags.Has(object.MonStatusAlert) && !(server.MonsterSightFacingDot(monster, candidate) >= 0.5) {
		return
	}
	if world.CanInteract(monster, candidate, 0) {
		addMonsterSightTarget_5287B0(monster, candidate)
	}
}

// UpdateMonsterSight_5281F0 checks retained targets, acquires new targets, and
// schedules the next scan as in GAME.EXE 005281F0 (PE32 file offset 0x1281F0).
func UpdateMonsterSight_5281F0(monster *server.Object) {
	if monster == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	world := GetServer().S()
	if monster.Flags().Has(object.FlagDead) && !world.IsZombie(monster) {
		return
	}
	update := monster.UpdateDataMonster()
	sightRange := float32(250.0)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		sightRange = 640.0
	}
	if !(sightRange >= update.SightRange) { // GAME.EXE 00528247 tests x87 C0.
		sightRange = update.SightRange
	}

	frame := world.Frame()
	traceRetainedTargets := frame-update.LastSightTraceFrame > 2*world.TickRate()
	if traceRetainedTargets {
		update.LastSightTraceFrame = frame
	}
	reselectEnemy := removeLostMonsterSightTargets_5282A1(world, monster, update, sightRange, traceRetainedTargets)
	if update.CurrentEnemy != nil && update.CurrentEnemy.HasEnchant(server.ENCHANT_CHARMING) {
		reselectEnemy = true
	}

	// Retention can run a script before 0052838D reads the scan clock.
	frame = world.Frame()
	if (update.CurrentEnemy == nil || frame-update.LastEnemyScanFrame > 2*world.TickRate()) &&
		(update.NextEnemyScanFrame <= frame || frame == server.MonsterSightScanOverrideFrame_833B18()) {
		world.Map.VisitObjectsInCircle_517F90(&monster.WorldPosition, sightRange, func(candidate *server.Object) {
			considerMonsterSightCandidate_5286D0(candidate, monster)
		})
		scanFrame := world.Frame() // GAME.EXE 005283CE–005283E2, after the sighted callbacks.
		update.LastEnemyScanFrame = scanFrame
		update.LastSightTraceFrame = scanFrame
		reselectEnemy = true
	}
	if reselectEnemy {
		previousEnemyNetCode := uint32(0)
		if update.CurrentEnemy != nil {
			previousEnemyNetCode = update.CurrentEnemy.NetCode
		}
		world.MonsterSelectEnemy528610(monster)
		if update.CurrentEnemy != nil && previousEnemyNetCode != 0 && previousEnemyNetCode != update.CurrentEnemy.NetCode {
			update.PreviousEnemyNetCode = previousEnemyNetCode
		}
	}
	if update.LastEnemyScanFrame == world.Frame() {
		scheduleMonsterSightScan_528437(world, monster, update, sightRange)
	}
}

func removeLostMonsterSightTargets_5282A1(world *server.Server, monster *server.Object, update *server.MonsterUpdateData, sightRange float32, traceRetainedTargets bool) bool {
	removedTarget := false
	for targetIndex := 0; targetIndex < update.SightTargetCount_528560(); {
		target := update.SightTargets[targetIndex]
		lostSight := target == nil
		if target != nil {
			lostSight = target.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
				!world.CanSee(monster, target, 0) ||
				!monster.MonsterSightKeepsPosition5281F0(target, sightRange) ||
				traceRetainedTargets && !world.CanInteract(monster, target, 0)
		}
		if lostSight {
			removeMonsterSightTarget_528560(monster, targetIndex)
			removedTarget = true
			continue
		}
		targetIndex++
	}
	return removedTarget
}

func scheduleMonsterSightScan_528437(world *server.Server, monster *server.Object, update *server.MonsterUpdateData, sightRange float32) {
	if update.StatusFlags.Has(object.MonStatusCanSeeFriends) || noxflags.HasGame(noxflags.GameOnline) || update.CurrentEnemy != nil {
		delay := uint32(world.Rand.Logic.IntClamp(5, 10))
		update.NextEnemyScanFrame = world.Frame() + delay
		return
	}
	idleScanDelay := 5 * world.TickRate()
	// 00528475 stores the distance as binary32 for both checks and the delay.
	nearestEnemyDistance := storeFloat32TowardZero(world.NearestEnemyDistance_5336D0(monster))
	update.NearestEnemyDistanceBits = math.Float32bits(nearestEnemyDistance)
	switch {
	case !(nearestEnemyDistance >= 0): // 00528492 tests x87 C0, including unordered.
		update.NextEnemyScanFrame = world.Frame() + idleScanDelay
	case nearestEnemyDistance > sightRange:
		// 005284D2 through 005284F2 use the stored distance and a signed frame count.
		distanceBeyondSight := addFloat64TowardZero(float64(nearestEnemyDistance), -float64(sightRange))
		scaled := mulFloat64TowardZero(distanceBeyondSight, float64(int32(idleScanDelay)))
		searchSpan := addFloat64TowardZero(1000, -float64(sightRange))
		delay := divFloat64TowardZero(scaled, searchSpan)
		update.NextEnemyScanFrame = world.Frame() + uint32(x87TruncQwordLow(delay)) + 10
	default:
		delay := uint32(world.Rand.Logic.IntClamp(5, 10))
		update.NextEnemyScanFrame = world.Frame() + delay
	}
}

// Deprecated: Use UpdateMonsterSight_5281F0.
func Nox_xxx_unitUpdateSightMB_5281F0(monster *server.Object) {
	UpdateMonsterSight_5281F0(monster)
}
