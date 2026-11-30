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

func monsterSelectEnemyNative528610(monster *server.Object) {
	if monster == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	ud := monster.UpdateDataMonster()
	ud.CurrentEnemy = nil
	bestDistance := float32(100000000.0)
	for i := 0; i < ud.MonsterSeenEnemyCount528560(); i++ {
		target := ud.SeenEnemies[i]
		if target == ud.PreferredEnemy {
			ud.CurrentEnemy = target
			return
		}
		if target == nil || !GetServer().S().IsEnemyTo(monster, target) || !monsterSightKillable528190(target) {
			continue
		}
		delta := target.Pos().Sub(monster.Pos())
		distance := delta.X*delta.X + delta.Y*delta.Y
		if distance < bestDistance {
			bestDistance = distance
			ud.CurrentEnemy = target
		}
	}
}

func monsterSeeEnemyNative5287B0(monster, target *server.Object) {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return
	}
	ud := monster.UpdateDataMonster()
	if ud.MonsterSeenEnemyCount528560() == len(ud.SeenEnemies) {
		farthestIndex := -1
		farthestDistance := float32(0)
		for i, seen := range ud.SeenEnemies {
			if seen == nil {
				continue
			}
			delta := seen.Pos().Sub(monster.Pos())
			distance := delta.X*delta.X + delta.Y*delta.Y
			if distance > farthestDistance {
				farthestDistance = distance
				farthestIndex = i
			}
		}
		delta := target.Pos().Sub(monster.Pos())
		if farthestIndex < 0 || farthestDistance <= delta.X*delta.X+delta.Y*delta.Y {
			return
		}
		monsterLostSightNative528560(monster, farthestIndex)
	}
	if !ud.MonsterAppendSeenEnemy5287B0(target) {
		return
	}

	s := GetServer().S()
	frame := s.Frame()
	if frame > ud.Field134 && s.IsEnemyTo(monster, target) && (!s.IsZombie(monster) || !monster.Flags().Has(object.FlagDead)) {
		if soundSet := ud.SoundSet122; soundSet != nil {
			id := *(*uint32)(unsafe.Add(soundSet, 68))
			if id != 0 {
				s.Audio.EventObj(sound.ID(int32(id)), monster, 0, 0)
			}
		}
		ud.Field134 = frame + uint32(s.Rand.Logic.IntClamp(int(2*s.TickRate()), int(4*s.TickRate())))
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
	if !ud.StatusFlags.Has(object.MonsterStatus(0x400)) && !s.IsEnemyTo(monster, candidate) {
		return
	}
	if ud.MonsterHasSeenEnemy528950(candidate) {
		return
	}
	if !ud.StatusFlags.Has(object.MonsterStatus(0x100)) {
		delta := candidate.Pos().Sub(monster.Pos())
		distance := float32(math.Sqrt(float64(delta.X*delta.X+delta.Y*delta.Y))) + 0.001
		direction := monster.Direction1.Vec()
		if delta.Y/distance*direction.Y+delta.X/distance*direction.X < 0.5 {
			return
		}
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
	checkInteraction := frame-ud.Field303 > 2*s.TickRate()
	if checkInteraction {
		ud.Field303 = frame
	}
	changed := false
	for i := 0; i < ud.MonsterSeenEnemyCount528560(); {
		target := ud.SeenEnemies[i]
		remove := target == nil
		if target != nil {
			delta := monster.Pos().Sub(target.Pos())
			moved := monster.Pos().Sub(monster.PrevPos)
			limit := sightRange + 30.0
			remove = target.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
				!s.CanSee(monster, target, 0) ||
				delta.X*delta.X+delta.Y*delta.Y > limit*limit ||
				moved.X*moved.X+moved.Y*moved.Y > 1000.0 ||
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
	if (ud.CurrentEnemy == nil || frame-ud.Field301 > 2*s.TickRate()) &&
		(ud.Field302 <= frame || frame == memmap.Uint32(0x5D4594, 2487684)) {
		s.Map.EachObjInCircle(monster.Pos(), sightRange, func(candidate *server.Object) bool {
			monsterUpdateSeenNative5286D0(candidate, monster)
			return true
		})
		ud.Field301 = frame
		ud.Field303 = frame
		changed = true
	}
	if changed {
		oldNetCode := uint32(0)
		if ud.CurrentEnemy != nil {
			oldNetCode = ud.CurrentEnemy.NetCode
		}
		monsterSelectEnemyNative528610(monster)
		if ud.CurrentEnemy != nil && oldNetCode != 0 && oldNetCode != ud.CurrentEnemy.NetCode {
			ud.Field300 = oldNetCode
		}
	}
	if ud.Field301 != frame {
		return
	}
	if ud.StatusFlags.Has(object.MonsterStatus(0x400)) || noxflags.HasGame(noxflags.GameOnline) || ud.CurrentEnemy != nil {
		ud.Field302 = frame + uint32(s.Rand.Logic.IntClamp(5, 10))
		return
	}
	delayBase := 5 * s.TickRate()
	distance := s.Sub5336D0(monster)
	ud.Field131 = math.Float32bits(float32(distance))
	switch {
	case distance < 0:
		ud.Field302 = frame + delayBase
	case distance > float64(sightRange):
		ud.Field302 = frame + uint32((distance-float64(sightRange))*float64(delayBase)/(1000.0-float64(sightRange))) + 10
	default:
		ud.Field302 = frame + uint32(s.Rand.Logic.IntClamp(5, 10))
	}
}

func Nox_xxx_unitUpdateSightMB_5281F0(a1 *server.Object) {
	monsterUpdateSightNative5281F0(a1)
}

func Nox_xxx_monsterMainAIFn_547210(a1 *server.Object) {
	if GetServer().S().MonsterMainNativeRuntime547210(a1, server.MonsterMainRuntime547210{
		AudioEvent: func(id uint32, unit *server.Object) {
			GetServer().S().Audio.EventObj(sound.ID(int32(id)), unit, 0, 0)
		},
		ScriptCallback: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			GetServer().NoxScriptC().ScriptCallback(block, caller, trigger, event)
		},
		GUICursorActive: func() bool {
			return memmap.Uint32(0x5D4594, 1096672) != 0
		},
		FindObjectAtCursor: Nox_xxx_findObjectAtCursor_54AF40,
		TileAt:             Nox_xxx_tileNFromPoint_411160,
		SearchEdible:       GetServer().S().MonsterSearchEdible544A00,
		SearchWeapon: func(unit *server.Object, radius float32) *server.Object {
			return GetServer().S().MonsterSearchWeapon544AE0(unit, radius, Nox_xxx_playerClassCanUseItem_57B3D0)
		},
		PlaceInventory: Nox_xxx_inventoryServPlace_4F36F0,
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

func Nox_xxx_updateNPCAnimData_50A850(a1 *server.Object) {
	server.MonsterAnimationUpdateNative50A850(a1, monsterAnimationUpdateRuntimeNative50A850())
}

func Nox_xxx_monsterMimicCheckMorph_534950(a1 *server.Object) {
	mimicCheckMorphCall534950(a1)
}

func Nox_xxx_monsterTestBlockShield_533E70(a1 *server.Object) int {
	return monsterTestBlockShield533E70(a1)
}

var mimicCheckMorphCall534950 = func(obj *server.Object) {
	GetServer().S().MimicCheckMorph534950(obj)
}

func monsterTestBlockShield533E70(unit *server.Object) int {
	found := memmap.PtrUint32(0x5D4594, 2487956)
	*found = 0
	// The radius is 100. GAME.EXE 00533E8D seeds the best distance with
	// different bits (0x4e6e6b28, or 1e9), admitting the radius boundary.
	*memmap.PtrUint32(0x5D4594, 2487988) = 0x4e6e6b28
	GetServer().S().Map.EachMissileInCirclePtr518170(&unit.PosVec, 100, func(missile *server.Object) bool {
		considerShieldBlockMissile533EB0(unit, missile)
		return true
	})
	return int(*found)
}

func considerShieldBlockMissile533EB0(unit, missile *server.Object) {
	previous := missile.PrevPos
	if !canCollideExcludedTeam54E6F0(unit, missile) {
		return
	}
	dir := int32(int16(unit.Direction1))
	if twoPointsAndDirection4E6E50(unit.PosVec, dir, previous)&1 == 0 {
		return
	}
	direction := *(*types.Pointf)(memmap.PtrOff(0x587000, uintptr(194136+8*dir)))
	distance, incoming := server.ShieldBlockApproach533EB0(unit.PosVec, missile.PosVec, missile.VelVec, direction)
	if !incoming || !GetServer().S().CanInteract(unit, missile, 0) {
		return
	}
	best := memmap.PtrFloat32(0x5D4594, 2487988)
	if !(distance >= *best) {
		*memmap.PtrUint32(0x5D4594, 2487956) = 1
		*best = distance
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
		(!server.UnitsHaveSameTeam4EC520(first, second) || noxflags.HasGamePlay(1))
}

func weaponAnimation4FA280(mask uint32) int32 {
	for bit := uint(2); bit < 27; bit++ {
		if mask&(1<<bit) != 0 {
			return int32(memmap.Uint32(0x587000, uintptr(215824+4*bit)))
		}
	}
	return 0
}

func forgetMonsterTarget(monster, target *server.Object) bool {
	if monster == nil || target == nil || !monster.Class().Has(object.ClassMonster) {
		return false
	}
	index := monster.UpdateDataMonster().MonsterSeenEnemyIndex528950(target)
	return monsterLostSightNative528560(monster, index)
}

func Sub_528990(target *server.Object) {
	for monster := GetServer().S().Objs.UpdatableList; monster != nil; monster = monster.UpdatableNext {
		if !monster.Class().Has(object.ClassMonster) || monster.Flags().Has(object.FlagDestroyed) {
			continue
		}
		forgetMonsterTarget(monster, target)
		monsterSelectEnemyNative528610(monster)
	}
}
