package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// MonsterActionFightStartRuntime531E20 contains the engine services called by
// GAME.EXE 00531E20. Keeping them at the boundary makes the original call
// order testable while all pointer-bearing state stays in Go.
type MonsterActionFightStartRuntime531E20 struct {
	AudioEvent                 func(uint32, *Object)
	ScriptCallback             func(*ScriptCallback, *Object, *Object, ScriptEventType)
	OverrideSightScanThisFrame func()
	UpdateSight                func(*Object)
}

func monsterActionFightStart531E20(unit *Object, runtime MonsterActionFightStartRuntime531E20) uint32 {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	// The entry caches its update before the class-gated sound getter. The
	// remaining script/status work has no monster-class guard in GAME.EXE.
	update := (*MonsterUpdateData)(unit.UpdateData)
	if runtime.AudioEvent != nil && unit.ObjClass.Has(object.ClassMonster) && update.SoundSet != nil {
		runtime.AudioEvent(*(*uint32)(unsafe.Add(update.SoundSet, 5*4)), unit)
	}
	if runtime.ScriptCallback != nil {
		runtime.ScriptCallback(&update.ScriptChangeFocus, update.CurrentEnemy, unit, NoxEventMonsterFightStart)
	}
	update.StatusFlags |= object.MonStatusAlert
	if runtime.OverrideSightScanThisFrame != nil {
		runtime.OverrideSightScanThisFrame()
	}
	if runtime.UpdateSight != nil {
		runtime.UpdateSight(unit)
	}
	// Audio, script and sight can replace UpdateData. The original calls
	// 534750 here, reloading the live record for its run flag and return.
	return monsterActionRunStart534750(unit)
}

// MonsterActionFightStart531E20 restores GAME.EXE 00531E20 without loading
// Object.UpdateData through the original 32-bit offset-748 pointer slot.
func (s *Server) MonsterActionFightStart531E20(unit *Object, runtime MonsterActionFightStartRuntime531E20) uint32 {
	return monsterActionFightStart531E20(unit, runtime)
}

func monsterActionFightEnd531E90(unit *Object) uint32 {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	update := (*MonsterUpdateData)(unit.UpdateData)
	update.StatusFlags &^= object.MonStatusAlert
	return monsterActionRunEnd534780(unit)
}

// MonsterActionFightEnd531E90 restores GAME.EXE 00531E90.
func (s *Server) MonsterActionFightEnd531E90(unit *Object) uint32 {
	return monsterActionFightEnd531E90(unit)
}

type monsterActionFightHooks531EC0 struct {
	frame          func() uint32
	tickRate       func() uint32
	findDeadTarget func(types.Pointf, uint32) bool
	buffSelf       func(*Object) bool
	castOffensive  func(*Object, *Object) bool
	castRelated    func(*Object, *Object) bool
	distance       func(*Object, *Object) float64
	push           func(ai.ActionType, ...any) *AIStackItem
	pop            func() int
}

func monsterFightCanShoot534280(unit *Object, update *MonsterUpdateData) bool {
	if unit.SubClass().Has(object.SubClass(object.MonsterNPC)) {
		return update.WeaponEquipFlags&0x47f00fe != 0
	}
	return update.MonsterDef != nil && update.MonsterDef.MissileThingName[0] != 0
}

func monsterFightCanMelee534220(unit *Object, update *MonsterUpdateData) bool {
	if update.StatusFlags.Has(object.MonStatusCanCastSpells) {
		return false
	}
	if unit.SubClass().Has(object.SubClass(object.MonsterNPC)) {
		return !monsterFightCanShoot534280(unit, update)
	}
	return update.MonsterDef != nil && update.MonsterDef.MeleeAttackRange > 0
}

func monsterFightPush531C10(hooks monsterActionFightHooks531EC0, action ai.ActionType, args ...any) *AIStackItem {
	item := hooks.push(action)
	if item != nil {
		item.SetArgs(args...)
	}
	return item
}

func monsterFightSchedulePursuit531C10(target *Object, hooks monsterActionFightHooks531EC0) uintptr {
	monsterFightPush531C10(hooks, ai.DEPENDENCY_NO_NEW_ENEMY, target)
	monsterFightPush531C10(hooks, ai.DEPENDENCY_ALIVE, target)
	item := hooks.push(ai.ACTION_MOVE_TO)
	if item != nil {
		item.SetArgs(target.WorldPosition, target)
	}
	return uintptr(unsafe.Pointer(item))
}

func monsterFightScheduleMelee531C60(unit, target *Object, hooks monsterActionFightHooks531EC0) uintptr {
	// The entry caches this record before PushAction can cancel an action.
	// Admission belongs to PushAction; these original leaf reads are ungated.
	update := (*MonsterUpdateData)(unit.UpdateData)
	monsterFightPush531C10(hooks, ai.DEPENDENCY_NO_NEW_ENEMY, target)
	monsterFightPush531C10(hooks, ai.DEPENDENCY_ALIVE, target)
	if monsterFightCanShoot534280(unit, (*MonsterUpdateData)(unit.UpdateData)) {
		item := hooks.push(ai.DEPENDENCY_OBJECT_CLOSER_THAN)
		if item != nil && update.MonsterDef != nil {
			// FMUL of two binary32 operands is exact at precision 53. The
			// subsequent FSTPS uses gameplay's round-toward-zero mode.
			rangeValue := float32(monsterMoveToRunSpill544440(float64(update.MonsterDef.MissileAttackRange) * float64(float32(0.60000002))))
			item.SetArgs(rangeValue)
			item.Args[2] = uintptr(unsafe.Pointer(target))
		}
	}
	monsterFightPush531C10(hooks, ai.DEPENDENCY_CAN_SEE, target)
	hooks.push(ai.ACTION_MELEE_ATTACK)
	monsterFightPush531C10(hooks, ai.ACTION_FACE_OBJECT, target)
	item := hooks.push(ai.DEPENDENCY_OBJECT_FARTHER_THAN)
	if item != nil && update.MonsterDef != nil {
		item.SetArgs(update.MonsterDef.MeleeAttackRange)
		item.Args[2] = uintptr(unsafe.Pointer(target))
	}
	if unit.SubClass().Has(object.SubClass(object.MonsterNPC)) {
		hooks.push(ai.DEPENDENCY_WAIT_FOR_STAMINA)
		hooks.push(ai.DEPENDENCY_OR)
	}
	item = hooks.push(ai.ACTION_MOVE_TO)
	if item != nil {
		item.SetArgs(target.WorldPosition, target)
	}
	return uintptr(unsafe.Pointer(item))
}

func monsterFightHoldPosition534710(unit *Object) bool {
	return MonsterHoldPosition534710(unit)
}

func monsterFightScheduleMissile531D50(unit, target *Object, hooks monsterActionFightHooks531EC0) uintptr {
	update := (*MonsterUpdateData)(unit.UpdateData)
	monsterFightPush531C10(hooks, ai.DEPENDENCY_NO_NEW_ENEMY, target)
	monsterFightPush531C10(hooks, ai.DEPENDENCY_CAN_SEE, target)
	item := hooks.push(ai.ACTION_MISSILE_ATTACK)
	if item != nil {
		item.SetArgs(target.WorldPosition, target)
	}
	monsterFightPush531C10(hooks, ai.ACTION_FACE_OBJECT, target)
	if monsterFightHoldPosition534710(unit) {
		return 1
	}
	monsterFightPush531C10(hooks, ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE, target)
	item = hooks.push(ai.DEPENDENCY_OBJECT_FARTHER_THAN)
	if item != nil && update.MonsterDef != nil {
		item.SetArgs(update.MonsterDef.MissileAttackRange)
		item.Args[2] = uintptr(unsafe.Pointer(target))
	}
	hooks.push(ai.DEPENDENCY_OR)
	item = hooks.push(ai.ACTION_MOVE_TO)
	if item != nil {
		item.SetArgs(target.WorldPosition, target)
	}
	return uintptr(unsafe.Pointer(item))
}

func monsterFightSelectAttack531B40(unit, target *Object, hooks monsterActionFightHooks531EC0) uintptr {
	update := (*MonsterUpdateData)(unit.UpdateData)
	if !unit.HasEnchant(ENCHANT_ANTI_MAGIC) && hooks.castRelated(unit, target) {
		return 1
	}
	// Predicates reload the live record after the spell callback, whereas
	// the range comparison still uses the entry's cached definition.
	live := (*MonsterUpdateData)(unit.UpdateData)
	if monsterFightCanShoot534280(unit, live) {
		if monsterFightCanMelee534220(unit, live) &&
			!(hooks.distance(unit, target) >= float64(update.MonsterDef.MissileAttackRange)*0.5) {
			// Original FCOM tests C0, including unordered. The half range
			// remains in the x87 register without a binary32 spill.
			return monsterFightScheduleMelee531C60(unit, target, hooks)
		}
		return monsterFightScheduleMissile531D50(unit, target, hooks)
	}
	if monsterFightCanMelee534220(unit, live) {
		return monsterFightScheduleMelee531C60(unit, target, hooks)
	}
	if !live.StatusFlags.Has(object.MonStatusCanCastSpells) {
		return monsterFightSchedulePursuit531C10(target, hooks)
	}
	return 1
}

func monsterFightKillable528190(target *Object) bool {
	if target == nil {
		return false
	}
	return ObjectKillableNative528190(target) != 0
}

// monsterActionFightResult531EC0 handles one FIGHT action and retains the
// low byte returned by the original C entry.
func monsterActionFightResult531EC0(unit *Object, hooks monsterActionFightHooks531EC0) (byte, bool) {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) ||
		hooks.frame == nil || hooks.tickRate == nil || hooks.buffSelf == nil ||
		hooks.castOffensive == nil || hooks.castRelated == nil || hooks.distance == nil ||
		hooks.push == nil || hooks.pop == nil {
		return 0, false
	}
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil || head.Type() != ai.ACTION_FIGHT {
		return 0, false
	}

	frame := hooks.frame()
	if frame-head.ArgU32(2) > 10*hooks.tickRate() {
		return byte(hooks.pop()), true
	}
	if target := update.CurrentEnemy; target != nil {
		head.Args[2] = uintptr(frame)
		if !monsterFightKillable528190(target) {
			return byte(hooks.pop()), true
		}
		if !unit.HasEnchant(ENCHANT_ANTI_MAGIC) {
			if hooks.buffSelf(unit) || hooks.castOffensive(unit, update.CurrentEnemy) {
				return 1, true
			}
		}
		return byte(monsterFightSelectAttack531B40(unit, update.CurrentEnemy, hooks)), true
	}

	if monsterFightHoldPosition534710(unit) {
		return byte(hooks.pop()), true
	}
	if hooks.findDeadTarget != nil && hooks.findDeadTarget(head.ArgPos(0), update.PreviousEnemyNetCode) {
		hooks.pop()
		mark := update.PreviousEnemyNetCode
		if update.HeardSourceNetCode == mark {
			update.HeardSoundID = 0
		}
		return byte(mark), true
	}

	// The original keeps both deltas and squares in the x87 registers.
	// Its FCOMP checks C0, so less and unordered both end the action.
	remembered := head.ArgPos(0)
	dx := monsterMoveToRunAddChop53_544434(float64(remembered.X), -float64(unit.WorldPosition.X))
	dy := monsterMoveToRunAddChop53_544434(float64(remembered.Y), -float64(unit.WorldPosition.Y))
	square := monsterMoveToRunAddChop53_544434(monsterMoveToRunSquareChop53_544434(dy), monsterMoveToRunSquareChop53_544434(dx))
	if !(square >= 64) {
		return byte(hooks.pop()), true
	}
	hooks.push(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
	item := hooks.push(ai.ACTION_MOVE_TO)
	if item != nil {
		item.SetArgs(head.ArgPos(0), uint32(0))
	}
	return byte(uintptr(unsafe.Pointer(item))), true
}

func monsterActionFight531EC0(unit *Object, hooks monsterActionFightHooks531EC0) bool {
	_, handled := monsterActionFightResult531EC0(unit, hooks)
	return handled
}

// MonsterActionFightRuntime531EC0 supplies root-level services used by the
// original fight selector but owned outside the server package.
type MonsterActionFightRuntime531EC0 struct {
	Distance  func(*Object, *Object) float64
	CanSummon func(*Object, int) bool
}

// MonsterActionFight531EC0 binds the complete FIGHT branch to the live spell
// registry, duration list, logic RNG, object index and action stack.
func (s *Server) MonsterActionFight531EC0(unit *Object, runtime MonsterActionFightRuntime531EC0) bool {
	_, handled := s.monsterActionFight531EC0(unit, runtime)
	return handled
}

// MonsterActionFightResult531EC0 returns the original char result for C callers.
func (s *Server) MonsterActionFightResult531EC0(unit *Object, runtime MonsterActionFightRuntime531EC0) byte {
	result, _ := s.monsterActionFight531EC0(unit, runtime)
	return result
}

func (s *Server) monsterActionFight531EC0(unit *Object, runtime MonsterActionFightRuntime531EC0) (byte, bool) {
	spellHooks := s.monsterFightSpellHooks540B90(runtime.CanSummon)
	return monsterActionFightResult531EC0(unit, monsterActionFightHooks531EC0{
		frame:    s.Frame,
		tickRate: s.TickRate,
		findDeadTarget: func(pos types.Pointf, netCode uint32) bool {
			found := false
			s.Map.EachObjInCircle(pos, 30, func(candidate *Object) bool {
				if monsterFightDeadTargetMatch532040(candidate, candidate.NetCode, netCode) {
					found = true
					return false
				}
				return true
			})
			return found
		},
		buffSelf: func(unit *Object) bool {
			return monsterFightBuffSelf540B90(unit, spellHooks)
		},
		castOffensive: func(unit, target *Object) bool {
			return monsterFightCastOffensive540F20(unit, target, spellHooks)
		},
		castRelated: func(unit, target *Object) bool {
			return monsterFightCastRelated540D90(unit, target, spellHooks)
		},
		distance: runtime.Distance,
		push:     unit.MonsterPushAction,
		pop:      unit.MonsterPopAction,
	})
}
