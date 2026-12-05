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

func monsterLostSightNative528560(monster *server.Object, index int) bool {
	if monster == nil || !monster.Class().Has(object.ClassMonster) {
		return false
	}
	ud := monster.UpdateDataMonster()
	if index < 0 || index >= ud.MonsterSeenEnemyCount528560() {
		return false
	}
	target := ud.SeenEnemies[index]
	if target != nil {
		if noxflags.HasEngine(noxflags.EngineShowAI) {
			ai.Log.Printf("%d: Lost sight of type %d(#%d)\n", GetServer().S().Frame(), target.TypeInd, target.NetCode)
		}
		GetServer().NoxScriptC().ScriptCallback(&ud.ScriptLostEnemy, target, monster, server.NoxEventMonsterLostEnemy)
	}
	_, ok := ud.MonsterRemoveSeenEnemyAt528560(index)
	return ok
}

func monsterSeeEnemyNative5287B0(monster, target *server.Object) {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	ud := monster.UpdateDataMonster()
	if ud.MonsterSeenEnemyCount528560() == len(ud.SeenEnemies) {
		index := ud.MonsterSeenEnemyReplacement5287B0(monster.PosVec, target.PosVec)
		if index < 0 {
			return
		}
		monsterLostSightNative528560(monster, index)
	}
	if !ud.MonsterAppendSeenEnemy5287B0(target) {
		return
	}

	s := GetServer().S()
	frame := s.Frame()
	if frame > ud.NextEnemySightSoundFrame && s.IsEnemyTo(monster, target) && (!s.IsZombie(monster) || !monster.Flags().Has(object.FlagDead)) {
		if soundSet := ud.SoundSet; soundSet != nil {
			id := *(*uint32)(unsafe.Add(soundSet, 68))
			if id != 0 {
				s.Audio.EventObj(sound.ID(int32(id)), monster, 0, 0)
			}
		}
		ud.NextEnemySightSoundFrame = frame + uint32(s.Rand.Logic.IntClamp(int(2*s.TickRate()), int(4*s.TickRate())))
	}
	GetServer().NoxScriptC().ScriptCallback(&ud.ScriptEnemySighted, target, monster, server.NoxEventMonsterSeeEnemy)
}

func monsterUpdateSeenNative5286D0(candidate, monster *server.Object) {
	if candidate == nil || monster == nil || candidate == monster || !monster.Class().Has(object.ClassMonster) {
		return
	}
	if !candidate.Class().HasAny(object.ClassMonster|object.ClassPlayer) || candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
		return
	}
	ud := monster.UpdateDataMonster()
	s := GetServer().S()
	if !ud.StatusFlags.Has(object.MonStatusCanSeeFriends) && !s.IsEnemyTo(monster, candidate) {
		return
	}
	if ud.MonsterHasSeenEnemy528950(candidate) {
		return
	}
	if !ud.StatusFlags.Has(object.MonStatusAlert) && !(server.MonsterSightFacingDot(monster, candidate) >= 0.5) {
		return
	}
	if s.CanInteract(monster, candidate, 0) {
		monsterSeeEnemyNative5287B0(monster, candidate)
	}
}

func monsterUpdateSightNative5281F0(monster *server.Object) {
	if monster == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	s := GetServer().S()
	if monster.Flags().Has(object.FlagDead) && !s.IsZombie(monster) {
		return
	}
	ud := monster.UpdateDataMonster()
	sightRange := float32(250.0)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		sightRange = 640.0
	}
	if ud.SightRange > sightRange {
		sightRange = ud.SightRange
	}

	frame := s.Frame()
	checkInteraction := frame-ud.EnemyInteractionFrame > 2*s.TickRate()
	if checkInteraction {
		ud.EnemyInteractionFrame = frame
	}
	changed := false
	for i := 0; i < ud.MonsterSeenEnemyCount528560(); {
		target := ud.SeenEnemies[i]
		remove := target == nil
		if target != nil {
			remove = target.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
				!s.CanSee(monster, target, 0) ||
				!monster.MonsterSightKeepsPosition5281F0(target, sightRange) ||
				checkInteraction && !s.CanInteract(monster, target, 0)
		}
		if remove {
			monsterLostSightNative528560(monster, i)
			changed = true
			continue
		}
		i++
	}
	if ud.CurrentEnemy != nil && ud.CurrentEnemy.HasEnchant(server.ENCHANT_CHARMING) {
		changed = true
	}
	if (ud.CurrentEnemy == nil || frame-ud.LastEnemyScanFrame > 2*s.TickRate()) &&
		(ud.NextEnemyScanFrame <= frame || frame == memmap.Uint32(0x5D4594, 2487684)) {
		s.Map.EachObjInCirclePtr517F90(&monster.PosVec, sightRange, func(candidate *server.Object) bool {
			monsterUpdateSeenNative5286D0(candidate, monster)
			return true
		})
		ud.LastEnemyScanFrame = frame
		ud.EnemyInteractionFrame = frame
		changed = true
	}
	if changed {
		oldNetCode := uint32(0)
		if ud.CurrentEnemy != nil {
			oldNetCode = ud.CurrentEnemy.NetCode
		}
		s.MonsterSelectEnemy528610(monster)
		if ud.CurrentEnemy != nil && oldNetCode != 0 && oldNetCode != ud.CurrentEnemy.NetCode {
			ud.PreviousEnemyNetCode = oldNetCode
		}
	}
	if ud.LastEnemyScanFrame != frame {
		return
	}
	if ud.StatusFlags.Has(object.MonStatusCanSeeFriends) || noxflags.HasGame(noxflags.GameOnline) || ud.CurrentEnemy != nil {
		ud.NextEnemyScanFrame = frame + uint32(s.Rand.Logic.IntClamp(5, 10))
		return
	}
	delayBase := 5 * s.TickRate()
	distance := s.NearestEnemyDistance_5336D0(monster)
	ud.NearestEnemyDistanceBits = math.Float32bits(float32(distance))
	switch {
	case distance < 0:
		ud.NextEnemyScanFrame = frame + delayBase
	case distance > float64(sightRange):
		ud.NextEnemyScanFrame = frame + uint32((distance-float64(sightRange))*float64(delayBase)/(1000.0-float64(sightRange))) + 10
	default:
		ud.NextEnemyScanFrame = frame + uint32(s.Rand.Logic.IntClamp(5, 10))
	}
}

func Nox_xxx_unitUpdateSightMB_5281F0(monster *server.Object) {
	monsterUpdateSightNative5281F0(monster)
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
		FindObjectAtCursor: Nox_xxx_findObjectAtCursor_54AF40,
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
	GetServer().S().Map.EachMissileInCirclePtr518170(&defender.PosVec, 100, func(missile *server.Object) bool {
		considerShieldBlockMissile533EB0(defender, missile)
		return true
	})
	return int(*found)
}

func considerShieldBlockMissile533EB0(defender, missile *server.Object) {
	previousMissilePos := missile.PrevPos
	if !canCollideExcludedTeam54E6F0(defender, missile) {
		return
	}
	facingIndex := int32(int16(defender.Direction1))
	if twoPointsAndDirection4E6E50(defender.PosVec, facingIndex, previousMissilePos)&1 == 0 {
		return
	}
	facing := *(*types.Pointf)(memmap.PtrOff(0x587000, uintptr(194136+8*facingIndex)))
	distance, incoming := server.ShieldBlockApproach533EB0(defender.PosVec, missile.PosVec, missile.VelVec, facing)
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

func forgetMonsterTarget(monster, target *server.Object) bool {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return false
	}
	index := monster.UpdateDataMonster().MonsterSeenEnemyIndex528950(target)
	return monsterLostSightNative528560(monster, index)
}

// ForgetTargetForMonsters_528990 removes the target from visibility lists and reselects each monster's enemy.
func ForgetTargetForMonsters_528990(target *server.Object) {
	s := GetServer().S()
	for monster := s.Objs.UpdatableList; monster != nil; monster = monster.UpdatableNext {
		if !monster.Class().Has(object.ClassMonster) || monster.Flags().Has(object.FlagDestroyed) {
			continue
		}
		forgetMonsterTarget(monster, target)
		s.MonsterSelectEnemy528610(monster)
	}
}
