package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
)

// FindSpellProjectileTarget_540610 follows the cursor and area search in GAME.EXE 00540610.
// The cursor gate checks includeSource against both 0 and 1. The area scan accepts any nonzero value.
func (s *Server) FindSpellProjectileTarget_540610(aimPos *types.Pointf, source Obj, spellFlags things.SpellFlags, radius float32, includeSource int, cursorOwner *Object) *Object {
	sourceObject := ToObject(source)
	if cursorOwner != nil && cursorOwner.Class().Has(object.ClassPlayer) && spellFlags.Has(things.SpellOffensive) {
		if cursorTarget := cursorOwner.UpdateDataPlayer().CursorTarget; cursorTarget != nil {
			if s.IsEnemyTo(cursorOwner, cursorTarget) && (includeSource == 1 || includeSource == 0 && sourceObject != cursorTarget) {
				return cursorTarget
			}
		}
	}
	var center types.Pointf
	if aimPos == nil {
		if sourceObject == nil {
			return nil
		}
		center = sourceObject.Pos()
	} else if sourceObject == nil || s.MapTraceRay(sourceObject.Pos(), *aimPos, MapTraceIncludeDoors|MapTraceIgnoreWindows) {
		center = *aimPos
	} else {
		// 005406CE reloads the source position after the failed trace.
		center = sourceObject.Pos()
	}

	add, spill := pointOnLineAddChop53_57C8A0, pointOnLineSpill57C8A0
	radius64 := float64(radius)
	search := spellProjectileTargetSearch{
		server:                 s,
		spellFlags:             spellFlags,
		includeSource:          includeSource != 0,
		source:                 sourceObject,
		center:                 center,
		radiusSquared:          spill(pointOnLineMulChop53_57C8A0(radius64, radius64)),
		nearestDistanceSquared: 1.0e8,
	}
	search.sourceOwner = sourceObject.FindOwnerChainPlayer()
	// 00540738 through 0054075C store each rectangle bound as binary32.
	bounds := types.Rectf{
		Min: types.Ptf(spill(add(float64(center.X), -radius64)), spill(add(float64(center.Y), -radius64))),
		Max: types.Ptf(spill(add(float64(center.X), radius64)), spill(add(float64(center.Y), radius64))),
	}
	s.Map.VisitObjectsInRect_517C10(&bounds, search.considerSpellProjectileTarget_540780)
	return search.nearestTarget
}

type spellProjectileTargetSearch struct {
	server                 *Server
	spellFlags             things.SpellFlags
	includeSource          bool
	source                 *Object
	sourceOwner            *Object
	center                 types.Pointf
	radiusSquared          float32
	nearestTarget          *Object
	nearestDistanceSquared float32
}

// considerSpellProjectileTarget_540780 handles the original rectangle callback.
func (search *spellProjectileTargetSearch) considerSpellProjectileTarget_540780(candidate *Object) {
	if !search.includeSource && search.source == candidate {
		return
	}
	class := candidate.Class()
	if !class.HasAny(object.MaskTargets) {
		return
	}
	if class.Has(object.ClassMonster) && candidate.SubClass().AsMonster().Has(object.MonsterNoSpellTarget) {
		return
	}
	if class.Has(object.ClassPlayer) && candidate.ControllingPlayer().StatusFlags&PlayerStatusObserver != 0 {
		return
	}
	if candidate.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
		return
	}
	if class.Has(object.ClassMonster) && candidate.SubClass().AsMonster().Has(object.MonsterNoTarget) {
		return
	}
	candidate.FindOwnerChainPlayer() // 005407FA calls the lookup and discards its result.
	if search.spellFlags.Has(things.SpellOffensive) && !search.server.IsEnemyTo(search.source, candidate) {
		return
	}

	// 0054082F stores the squared distance once, after the sum of both products.
	distanceSquared := pointOnLineSpill57C8A0(pointDistanceSquared53(search.center, candidate.Pos()))
	if distanceSquared > search.radiusSquared {
		return
	}
	if search.source != nil && !search.server.CanInteract(search.source, candidate, 0) {
		return
	}
	if search.sourceOwner != nil && !search.server.CanInteract(search.sourceOwner, candidate, 0) {
		return
	}
	// 0054087F tests x87 C0. Both less-than and unordered set it.
	if !(distanceSquared >= search.nearestDistanceSquared) {
		search.nearestTarget = candidate
		search.nearestDistanceSquared = distanceSquared
	}
}
