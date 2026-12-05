package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

type monsterActionGuardHooks546010 struct {
	Nearest          bool
	ObserveFacing    func(types.Pointf)
	frame            func() uint32
	tickRate         func() uint32
	noticeThreat     func() int
	lookAtDamager    func() bool
	interestingSound func() int
	random           func(int, int) int
	isMimic          func() bool
	isPlant          func() bool
	healSomeone      func() int
	push             func(ai.ActionType, ...any) *AIStackItem
}

func monsterGuardFacing546010(unit *Object, direction types.Pointf, nearest bool) bool {
	index := int32(int16(unit.FacingDirection)) * 2
	y := monsterGuardMul546010(float64(monsterConfusedDirectionFloat545140(index+1)), objectForceMemory32_52DF80(direction.Y), nearest)
	x := monsterGuardMul546010(float64(monsterConfusedDirectionFloat545140(index)), objectForceMemory32_52DF80(direction.X), nearest)
	return monsterGuardAdd546010(y, x, nearest) > float64(math.Float32frombits(0x3f666666))
}

func monsterGuardRecentSound546010(unit *Object, hooks monsterActionGuardHooks546010) bool {
	// Retain ordinary action admission outside the raw native entry.
	_ = unit.UpdateDataMonster()
	return unit.MonsterRecentSound545DA0(MonsterReactiveRuntime545DA0{
		Frame: hooks.frame, TickRate: hooks.tickRate, Random: hooks.random,
		Push: func(_ *Object, action ai.ActionType) *AIStackItem { return hooks.push(action) },
	})
}

// monsterActionGuard546010 retains the entry update/head addresses, then
// reloads live data after each accepted Push in the original store order.
func monsterActionGuard546010(unit *Object, hooks monsterActionGuardHooks546010) {
	if unit == nil || unit.UpdateData == nil || !unit.ObjClass.Has(object.ClassMonster) {
		return
	}
	update := unit.UpdateDataMonster()
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) {
		return
	}
	head := update.AIStackHead()
	if head.Type() != ai.ACTION_GUARD {
		return
	}
	if !unit.HasLowAggression_534440() && hooks.noticeThreat() != 0 {
		return
	}
	fight := func() {
		if item := hooks.push(ai.ACTION_FIGHT); item != nil {
			enemy := update.CurrentEnemy
			item.Args[0] = uintptr(math.Float32bits(enemy.WorldPosition.X))
			item.Args[1] = uintptr(math.Float32bits(enemy.WorldPosition.Y))
			item.Args[2] = uintptr(hooks.frame())
		}
	}
	if update.CurrentEnemy != nil {
		if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
			fight()
			return
		}
		if unit.HasModerateAggression_5343C0() {
			enemy := update.CurrentEnemy
			x := monsterGuardSub546010(float64(head.ArgF32(0)), objectForceMemory32_52DF80(enemy.WorldPosition.X), hooks.Nearest)
			y := monsterGuardSub546010(float64(head.ArgF32(1)), objectForceMemory32_52DF80(enemy.WorldPosition.Y), hooks.Nearest)
			sight := float64(update.SightRange)
			if monsterGuardMul546010(sight, sight, hooks.Nearest) > monsterGuardSquare546010(x, y, hooks.Nearest) {
				if hooks.isPlant() {
					if item := hooks.push(ai.DEPENDENCY_ENEMY_CLOSER_THAN); item != nil {
						item.Args[0] = uintptr(math.Float32bits(monsterGuardSpill546010(monsterGuardMul546010(float64(update.SightRange), float64(math.Float32frombits(0x3f866666)), hooks.Nearest), hooks.Nearest)))
					}
				} else {
					if item := hooks.push(ai.DEPENDENCY_UNDER_ATTACK); item != nil {
						item.Args[0] = 0
					}
					if item := hooks.push(ai.DEPENDENCY_LOCATION_CLOSER_THAN); item != nil {
						item.Args[0] = uintptr(math.Float32bits(monsterGuardSpill546010(monsterGuardMul546010(float64(update.SightRange), 1.5, hooks.Nearest), hooks.Nearest)))
						item.Args[2] = uintptr(head.ArgU32(0))
						item.Args[3] = uintptr(head.ArgU32(1))
					}
					hooks.push(ai.DEPENDENCY_OR)
				}
				fight()
			}
		}
	}
	if !hooks.isMimic() && hooks.lookAtDamager() {
		return
	}
	if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
		if hooks.interestingSound() != 0 {
			return
		}
	} else if !hooks.isMimic() && monsterGuardRecentSound546010(unit, hooks) {
		return
	}
	facing := func(direction types.Pointf) bool {
		if hooks.ObserveFacing != nil {
			hooks.ObserveFacing(direction)
		}
		return monsterGuardFacing546010(unit, direction, hooks.Nearest)
	}
	if (hooks.frame()+unit.NetCode)&15 == 0 {
		x := monsterGuardSub546010(float64(head.ArgF32(0)), objectForceMemory32_52DF80(unit.WorldPosition.X), hooks.Nearest)
		y := monsterGuardSub546010(float64(head.ArgF32(1)), objectForceMemory32_52DF80(unit.WorldPosition.Y), hooks.Nearest)
		if monsterGuardSquare546010(x, y, hooks.Nearest) > 64 {
			if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
				hooks.push(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				hooks.push(ai.DEPENDENCY_NO_INTERESTING_SOUND)
			}
			hooks.push(ai.DEPENDENCY_NOT_UNDER_ATTACK)
			if item := hooks.push(ai.ACTION_MOVE_TO); item != nil {
				item.Args[0] = uintptr(head.ArgU32(0))
				y := head.ArgU32(1)
				item.Args[2] = 0
				item.Args[1] = uintptr(y)
			}
			return
		}
		if hooks.isMimic() {
			direction := head.ArgU32(2)
			if !facing(monsterGuardDirection546010(direction)) {
				if item := hooks.push(ai.ACTION_FACE_ANGLE); item != nil {
					item.Args[0] = uintptr(direction)
				}
			}
		} else if update.SightTargetCount != 0 {
			target := update.CurrentEnemy
			if target == nil {
				// If no player qualifies, the original retains the first seen
				// object. ClassPlayer is the BYTE+8 bit, independent of flags.
				target = update.SightTargets[0]
				for i := 0; i < int(update.SightTargetCount) && i < len(update.SightTargets); i++ {
					if update.SightTargets[i].ObjClass.Has(object.ClassPlayer) {
						target = update.SightTargets[i]
						break
					}
				}
			}
			if !facing(monsterGuardTargetDirection546010(unit, target, hooks.Nearest)) {
				if item := hooks.push(ai.ACTION_FACE_OBJECT); item != nil {
					item.Args[0] = uintptr(target.CObj())
				}
			}
		} else {
			direction := head.ArgU32(2)
			if !facing(monsterGuardDirection546010(direction)) {
				hooks.push(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				if item := hooks.push(ai.ACTION_FACE_ANGLE); item != nil {
					item.Args[0] = uintptr(direction)
				}
			}
		}
	}
	if hooks.isMimic() || hooks.frame()-update.ActionResetFrame <= hooks.tickRate()/2 ||
		monsterGuardUnorderedEqual546010(unit.WorldPosition.X, unit.PreviousPosition.X) && monsterGuardUnorderedEqual546010(unit.WorldPosition.Y, unit.PreviousPosition.Y) {
		if !unit.HasEnchant(ENCHANT_ANTI_MAGIC) {
			hooks.healSomeone()
		}
	} else if item := hooks.push(ai.ACTION_FACE_LOCATION); item != nil {
		item.Args[0] = uintptr(math.Float32bits(unit.PreviousPosition.X))
		item.Args[1] = uintptr(math.Float32bits(unit.PreviousPosition.Y))
	}
}

// MonsterActionGuard546010 binds the restored guard action to the live server.
// interestingSound is supplied by the top-level game package while its tile
// and pathfinding compatibility callbacks remain there.
func (s *Server) MonsterActionGuard546010(unit *Object, interestingSound func(*Object) int) {
	monsterActionGuard546010(unit, monsterActionGuardHooks546010{
		frame:            s.Frame,
		tickRate:         s.TickRate,
		noticeThreat:     func() int { return unit.ReactToRecentDamage_545E60() },
		lookAtDamager:    unit.MonsterLookAtDamager,
		interestingSound: func() int { return interestingSound(unit) },
		random:           s.Rand.Logic.IntClamp,
		isMimic:          func() bool { return s.IsMimic(unit) },
		isPlant:          func() bool { return s.IsPlant(unit) },
		healSomeone:      func() int { return s.MonsterHealSomeone5411A0(unit) },
		push:             unit.MonsterPushAction,
	})
}
