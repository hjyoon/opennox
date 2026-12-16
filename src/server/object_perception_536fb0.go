package server

import (
	"math"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type sightObjectTypeIDs_536FB0 struct {
	pixie       uint32 // GAME.EXE 00536FC8 stores the index at 00833EA4 and gates all three lookups.
	hecubah     uint32 // GAME.EXE 00536FD7 stores the index at 00833EA8.
	necromancer uint32 // GAME.EXE 00536FE4 stores the index at 00833EAC.
}

// CanSee checks enchantments, invisible targets and Bomber stealth at GAME.EXE 00536FB0.
func (s *Server) CanSee(observer, target *Object, visibilityFlags int) bool {
	const ignoreInvisibility_53700B = 1
	sightTypes := &s.Types.fast.sightTypeIDs_833EA4
	if sightTypes.pixie == 0 {
		sightTypes.pixie = uint32(s.Types.IndByID("Pixie"))
		sightTypes.hecubah = uint32(s.Types.IndByID("Hecubah"))
		sightTypes.necromancer = uint32(s.Types.IndByID("Necromancer"))
	}
	if observer.HasEnchant(ENCHANT_BLINDED) {
		return false
	}
	if visibilityFlags&ignoreInvisibility_53700B == 0 && target.HasEnchant(ENCHANT_INVISIBLE) &&
		!s.canDetectInvisibleTarget_53701E(observer, target) {
		return false
	}
	if observer.Class().Has(object.ClassMonster) && observer.SubClass().AsMonster().Has(object.MonsterBomber) {
		return !s.Abils.HasAbilityExecution_4FC250(target, AbilityTreadLightly)
	}
	return true
}

func (s *Server) canDetectInvisibleTarget_53701E(observer, target *Object) bool {
	const invisibleTargetMaxSpeed_5CA8FC = 6
	sightTypes := &s.Types.fast.sightTypeIDs_833EA4
	observerType := uint32(observer.TypeInd)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if observerType == sightTypes.hecubah || observerType == sightTypes.necromancer {
			return true
		}
	} else if observer.HasEnchant(ENCHANT_INFRAVISION) {
		return true
	}
	if observerType == sightTypes.pixie {
		if owner := observer.ObjOwner; owner != nil && owner.HasEnchant(ENCHANT_INFRAVISION) {
			return true
		}
	}
	// GAME.EXE 005370B7 and 005370CB take the same branch for a faster or unordered component.
	return !(math.Abs(float64(target.HorizontalVelocity.X)) <= invisibleTargetMaxSpeed_5CA8FC &&
		math.Abs(float64(target.HorizontalVelocity.Y)) <= invisibleTargetMaxSpeed_5CA8FC)
}

// CanInteract applies the map sight trace after perception at GAME.EXE 005370E0.
func (s *Server) CanInteract(observer, target *Object, visibilityFlags int) bool {
	return s.CanSee(observer, target, visibilityFlags) && s.MapTraceVision(observer, target)
}

func (s *Server) CanSeeDir(observer, target *Object) bool {
	return s.CanInteract(observer, target, 0) && MonsterSightFacingDot(observer, target) > 0.5
}

func (observer *Object) CanSee(target *Object) bool {
	if observer == nil || target == nil {
		return false
	}
	from, to := observer.Pos(), target.Pos()
	if abs(from.X-to.X) > 512 || abs(from.Y-to.Y) > 512 {
		return false
	}
	return observer.Server().CanInteract(observer, target, 0)
}
