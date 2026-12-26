package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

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
	ForgetTargetForMonstersInWorld_528990(GetServer().S(), target)
}

func ForgetTargetForMonstersInWorld_528990(s *server.Server, target *server.Object) {
	for monster := s.Objs.UpdatableList; monster != nil; monster = monster.UpdatableNext {
		if !monster.Class().Has(object.ClassMonster) || monster.Flags().Has(object.FlagDestroyed) {
			continue
		}
		forgetMonsterSightTarget_528910(monster, target)
		s.MonsterSelectEnemy528610(monster)
	}
}
