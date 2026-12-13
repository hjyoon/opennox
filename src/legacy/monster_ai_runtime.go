package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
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
		removeMonsterSightTarget_528560(monster, targetIndex)
	}
	if !update.AppendSightTarget_5287B0(target) {
		return
	}

	world := GetServer().S()
	frame := world.Frame()
	if frame > update.NextEnemySightSoundFrame && world.IsEnemyTo(monster, target) && (!world.IsZombie(monster) || !monster.Flags().Has(object.FlagDead)) {
		if soundSet := update.SoundSet; soundSet != nil {
			recognizeSound := *(*uint32)(unsafe.Add(soundSet, monsterRecognizeSoundOffset_5288B0))
			if recognizeSound != 0 {
				world.Audio.EventObj(sound.ID(int32(recognizeSound)), monster, 0, 0)
			}
		}
		update.NextEnemySightSoundFrame = frame + uint32(world.Rand.Logic.IntClamp(int(2*world.TickRate()), int(4*world.TickRate())))
	}
	GetServer().NoxScriptC().ScriptCallback(&update.ScriptEnemySighted, target, monster, server.NoxEventMonsterSeeEnemy)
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
	if update.SightRange > sightRange {
		sightRange = update.SightRange
	}

	frame := world.Frame()
	traceRetainedTargets := frame-update.LastSightTraceFrame > 2*world.TickRate()
	if traceRetainedTargets {
		update.LastSightTraceFrame = frame
	}
	reselectEnemy := false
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
			reselectEnemy = true
			continue
		}
		targetIndex++
	}
	if update.CurrentEnemy != nil && update.CurrentEnemy.HasEnchant(server.ENCHANT_CHARMING) {
		reselectEnemy = true
	}
	if (update.CurrentEnemy == nil || frame-update.LastEnemyScanFrame > 2*world.TickRate()) &&
		(update.NextEnemyScanFrame <= frame || frame == server.MonsterSightScanOverrideFrame_833B18()) {
		world.Map.EachObjInCirclePtr517F90(&monster.WorldPosition, sightRange, func(candidate *server.Object) bool {
			considerMonsterSightCandidate_5286D0(candidate, monster)
			return true
		})
		update.LastEnemyScanFrame = frame
		update.LastSightTraceFrame = frame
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
	if update.LastEnemyScanFrame != frame {
		return
	}
	if update.StatusFlags.Has(object.MonStatusCanSeeFriends) || noxflags.HasGame(noxflags.GameOnline) || update.CurrentEnemy != nil {
		update.NextEnemyScanFrame = frame + uint32(world.Rand.Logic.IntClamp(5, 10))
		return
	}
	idleScanDelay := 5 * world.TickRate()
	// 00528475 stores the distance as binary32 for both checks and the delay.
	nearestEnemyDistance := storeFloat32TowardZero(world.NearestEnemyDistance_5336D0(monster))
	update.NearestEnemyDistanceBits = math.Float32bits(nearestEnemyDistance)
	switch {
	case !(nearestEnemyDistance >= 0): // 00528492 tests x87 C0, including unordered.
		update.NextEnemyScanFrame = frame + idleScanDelay
	case nearestEnemyDistance > sightRange:
		// 005284D2 through 005284F2 use the stored distance and a signed frame count.
		distanceBeyondSight := addFloat64TowardZero(float64(nearestEnemyDistance), -float64(sightRange))
		scaled := mulFloat64TowardZero(distanceBeyondSight, float64(int32(idleScanDelay)))
		searchSpan := addFloat64TowardZero(1000, -float64(sightRange))
		delay := divFloat64TowardZero(scaled, searchSpan)
		update.NextEnemyScanFrame = frame + uint32(x87TruncQwordLow(delay)) + 10
	default:
		update.NextEnemyScanFrame = frame + uint32(world.Rand.Logic.IntClamp(5, 10))
	}
}

// Deprecated: Use UpdateMonsterSight_5281F0.
func Nox_xxx_unitUpdateSightMB_5281F0(monster *server.Object) {
	UpdateMonsterSight_5281F0(monster)
}

func Nox_xxx_monsterMainAIFn_547210(monster *server.Object) {
	if GetServer().S().MonsterMainNativeRuntime547210(monster, server.MonsterMainRuntime547210{
		AudioEvent: func(id uint32, unit *server.Object) {
			GetServer().S().Audio.EventObj(sound.ID(int32(id)), unit, 0, 0)
		},
		ScriptCallback: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			GetServer().NoxScriptC().ScriptCallback(block, caller, trigger, event)
		},
		GUICursorActive: func() bool {
			return memmap.Uint32(0x5D4594, InGameHUDHiddenOffset_6E0174) != 0
		},
		FindObjectAtCursor: FindServerObjectAtCursor_54AF40,
		TileAt:             Nox_xxx_tileNFromPoint_411160,
		SearchEdible:       GetServer().S().MonsterSearchEdible544A00,
		SearchWeapon: func(unit *server.Object, radius float32) *server.Object {
			return GetServer().S().MonsterSearchWeapon544AE0(unit, radius, PlayerClassCanUseItem_57B3D0)
		},
		PlaceInventory: PlaceInventoryItem_4F36F0,
		UseByNetCode:   GetServer().S().UseByNetCode53F8E0,
		Distance:       objectDistance_4E6C00,
		TestShield:     Nox_xxx_monsterTestBlockShield_533E70,
		CastSpell: func(id int32, unit *server.Object, arg *server.SpellAcceptArg) {
			server.MonsterCastDirect541300(id, unit, arg, Nox_xxx_castSpellByUser_4FDD20)
		},
	}) {
		return
	}
	// The public C entry shares this native implementation; never recurse
	// into it as a PE32 fallback on an unhandled/invalid owner.
}

func Nox_xxx_updateNPCAnimData_50A850(monster *server.Object) {
	server.MonsterAnimationUpdateNative50A850(monster, monsterAnimationUpdateRuntimeNative50A850())
}

func Nox_xxx_monsterMimicCheckMorph_534950(mimic *server.Object) {
	mimicCheckMorphCall534950(mimic)
}

func Nox_xxx_monsterTestBlockShield_533E70(defender *server.Object) int {
	return monsterTestBlockShield533E70(defender)
}

var mimicCheckMorphCall534950 = func(mimic *server.Object) {
	GetServer().S().MimicCheckMorph534950(mimic)
}

const (
	shieldBlockMissileFoundOffset_833C28    = 2487956 // GAME.EXE 00533E74 clears the result.
	shieldBlockNearestDistanceOffset_833C48 = 2487988 // GAME.EXE 0053400C stores the closest accepted missile distance.
)

func monsterTestBlockShield533E70(defender *server.Object) int {
	found := memmap.PtrUint32(0x5D4594, shieldBlockMissileFoundOffset_833C28)
	*found = 0
	// The radius is 100. GAME.EXE 00533E8D seeds the best distance with
	// different bits (0x4e6e6b28, or 1e9), admitting the radius boundary.
	*memmap.PtrUint32(0x5D4594, shieldBlockNearestDistanceOffset_833C48) = 0x4e6e6b28
	GetServer().S().Map.EachMissileInCirclePtr518170(&defender.WorldPosition, 100, func(missile *server.Object) bool {
		considerShieldBlockMissile533EB0(defender, missile)
		return true
	})
	return int(*found)
}

func considerShieldBlockMissile533EB0(defender, missile *server.Object) {
	previousMissilePos := missile.PreviousPosition
	if !canCollideExcludedTeam54E6F0(defender, missile) {
		return
	}
	facingIndex := int32(int16(defender.FacingDirection))
	if twoPointsAndDirection4E6E50(defender.WorldPosition, facingIndex, previousMissilePos)&1 == 0 {
		return
	}
	facing := *(*types.Pointf)(memmap.PtrOff(0x587000, uintptr(194136+8*facingIndex)))
	distance, incoming := server.ShieldBlockApproach533EB0(defender.WorldPosition, missile.WorldPosition, missile.HorizontalVelocity, facing)
	if !incoming || !GetServer().S().CanInteract(defender, missile, 0) {
		return
	}
	nearestDistance := memmap.PtrFloat32(0x5D4594, shieldBlockNearestDistanceOffset_833C48)
	if !(distance >= *nearestDistance) {
		*memmap.PtrUint32(0x5D4594, shieldBlockMissileFoundOffset_833C28) = 1
		*nearestDistance = distance
	}
}

func canCollide54E730(first, second *server.Object) bool {
	if second.ObjClass&1 != 0 || first.Flags()&0x20 != 0 {
		return false
	}
	ff, sf := first.Flags(), second.Flags()
	if sf&0x60 != 0 || first.Collide == nil || second.Collide == nil {
		return false
	}
	if sf&0x80 != 0 {
		return true
	}
	owner := first.ObjOwner
	if ff&0x11 != 0 && sf&0x4000 != 0 || sf&0x11 != 0 && ff&0x4000 != 0 ||
		(ff|sf)&0x400 != 0 && server.UnitsHaveSameTeam4EC520(second, first) ||
		owner != nil && first.ObjClass&1 != 0 && first.ObjSubClass&2 == 0 && owner.ObjClass&2 != 0 && second.ObjClass&2 != 0 &&
			(!owner.IsEnemyTo(second) || server.UnitsHaveSameTeam4EC520(second, owner)) {
		return false
	}
	return true
}

func canCollideExcludedTeam54E6F0(first, second *server.Object) bool {
	return canCollide54E730(second, first) &&
		(!server.UnitsHaveSameTeam4EC520(first, second) || noxflags.HasGamePlay(noxflags.GameplayTeamDamage))
}

// forgetMonsterSightTarget_528910 finds and removes one tracked target as in
// GAME.EXE 00528910 (PE32 file offset 0x128910).
func forgetMonsterSightTarget_528910(monster, target *server.Object) bool {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return false
	}
	targetIndex := monster.UpdateDataMonster().SightTargetIndex_528950(target)
	return removeMonsterSightTarget_528560(monster, targetIndex)
}

// ForgetTargetForMonsters_528990 removes the target from each monster's sight
// list and reselects its enemy. GAME.EXE 00528990 (PE32 file offset 0x128990)
// walks the update list and skips destroyed monsters.
func ForgetTargetForMonsters_528990(target *server.Object) {
	s := GetServer().S()
	for monster := s.Objs.UpdatableList; monster != nil; monster = monster.UpdatableNext {
		if !monster.Class().Has(object.ClassMonster) || monster.Flags().Has(object.FlagDestroyed) {
			continue
		}
		forgetMonsterSightTarget_528910(monster, target)
		s.MonsterSelectEnemy528610(monster)
	}
}
