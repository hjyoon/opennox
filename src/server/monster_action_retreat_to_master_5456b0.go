package server

import (
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

type monsterActionRetreatToMasterHooks5456D0 struct {
	push func(ai.ActionType, ...any) *AIStackItem
	pop  func() int
}

// monsterRetreatToMasterActive545580 restores GAME.EXE 00545580: retreating
// continues while health is below ResumeLevel, or while a spell-casting
// monster is prevented from casting by Anti-Magic.
func monsterRetreatToMasterActive545580(unit *Object) bool {
	if !monsterCanResumeAttack545520(unit) {
		return true
	}
	if unit == nil || unit.UpdateData == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	return monsterCanCast2Data5455B0(unit, update)
}

// monsterActionRetreatToMaster5456D0 restores GAME.EXE 005456D0 with
// native-width owner and AI-stack pointers. When the owner is farther than the
// configured sight range plus 30 units, it schedules the original distance
// dependency followed by MOVE_TO.
func monsterActionRetreatToMaster5456D0(unit *Object, hooks monsterActionRetreatToMasterHooks5456D0) bool {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) || hooks.push == nil || hooks.pop == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil || head.Type() != ai.ACTION_RETREAT_TO_MASTER {
		return false
	}
	monsterRetreatToMasterCore5456D0(unit,
		func(action ai.ActionType) *AIStackItem { return hooks.push(action) },
		hooks.pop, monsterRetreatToMasterActive545580)
	return true
}

// MonsterRetreatToMasterNative5456D0 is the raw public entry. Its predicate
// retains original faults; the ordinary dispatcher above keeps its prior
// admission and guarded-health behavior while sharing the same update core.
func (unit *Object) MonsterRetreatToMasterNative5456D0(push func(ai.ActionType) *AIStackItem, pop func() int) {
	monsterRetreatToMasterCore5456D0(unit, push, pop, (*Object).MonsterRetreatActive545580)
}

func monsterRetreatToMasterCore5456D0(unit *Object, push func(ai.ActionType) *AIStackItem, pop func() int, active func(*Object) bool) {
	// 005456D6 reads owner before loading the cached MUD pointer. A null
	// owner goes directly to Pop without dereferencing MUD or health.
	owner := unit.ObjOwner
	update := (*MonsterUpdateData)(unit.UpdateData)
	if owner == nil || !active(unit) {
		pop()
		return
	}
	// 005456FB reloads the owner after the retreat predicate. FSUB/FADD
	// and Y-square/X-square/sum retain precision 53 / ToZero until
	// FCOMPP, with no binary32 spill or contracted distance sum.
	owner = unit.ObjOwner
	dx := monsterMoveToRunAddChop53_544434(float64(unit.WorldPosition.X), -float64(owner.WorldPosition.X))
	dy := monsterMoveToRunAddChop53_544434(float64(unit.WorldPosition.Y), -float64(owner.WorldPosition.Y))
	radius := monsterMoveToRunAddChop53_544434(float64(update.FollowRange), 30)
	ySquared := monsterMoveToRunSquareChop53_544434(dy)
	xSquared := monsterMoveToRunSquareChop53_544434(dx)
	distance := monsterMoveToRunAddChop53_544434(ySquared, xSquared)
	// 0054572F tests C0 alone: less and unordered both schedule movement.
	if !(monsterMoveToRunSquareChop53_544434(radius) >= distance) {
		if dependency := push(ai.DEPENDENCY_OBJECT_FARTHER_THAN); dependency != nil {
			// Push may invoke Cancel. The range remains entry-cached, but
			// the owner is live; 00545745..00545754 writes no Args[1].
			dependency.Args[0] = uintptr(math.Float32bits(update.FollowRange))
			dependency.Args[2] = uintptr(unit.ObjOwner.CObj())
		}
		if move := push(ai.ACTION_MOVE_TO); move != nil {
			// 00545766..0054577F loads raw X/Y after successful push,
			// then reloads the native owner identity for the final store.
			moveOwner := unit.ObjOwner
			move.Args[0] = uintptr(math.Float32bits(moveOwner.WorldPosition.X))
			move.Args[1] = uintptr(math.Float32bits(moveOwner.WorldPosition.Y))
			move.Args[2] = uintptr(unit.ObjOwner.CObj())
		}
	}
}

// MonsterActionRetreatToMaster5456D0 binds the restored update to the live
// native-width action stack.
func (s *Server) MonsterActionRetreatToMaster5456D0(unit *Object) bool {
	return monsterActionRetreatToMaster5456D0(unit, monsterActionRetreatToMasterHooks5456D0{
		push: unit.MonsterPushAction,
		pop:  unit.MonsterPopAction,
	})
}
