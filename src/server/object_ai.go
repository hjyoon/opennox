package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

var aiActions = make(map[ai.ActionType]AIAction)

type AIAction interface {
	Type() ai.ActionType
	Start(u *Object)
	Update(u *Object)
	End(u *Object)
	Cancel(u *Object)
}

func RegisterAIAction(act AIAction) {
	if _, ok := aiActions[act.Type()]; ok {
		panic("already registered")
	}
	aiActions[act.Type()] = act
}

func GetAIAction(typ ai.ActionType) AIAction {
	return aiActions[typ]
}

func aiStackEmptyAndIdle(u *Object) bool {
	ud := u.UpdateDataMonster()
	return ud.AIStackIndex == 0 && ai.ActionType(ud.AIStack[0].Action) == ai.ACTION_IDLE
}

type serverAI struct {
	StackChanged bool
	Paths        serverAIPaths
}

func (obj *Object) MaybePrintAIStack(event string) {
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		obj.UpdateDataMonster().PrintAIStack(obj.Server().Frame(), event)
	}
}

func (obj *Object) MonsterActionReset() {
	s := obj.Server()
	ud := obj.UpdateDataMonster()
	monsterActionResetRecord50A110(ud, s.Frame)
}

func monsterActionResetRecord50A110(ud *MonsterUpdateData, frame func() uint32) {
	ud.DetailedPathCount = 0
	ud.DetailedPathIndex = 0
	ud.WaypointCount = 0
	ud.WaypointIndex = 0
	ud.AnimationFrame = 0
	ud.AnimationFrameTicks = 0
	ud.AnimationFinished = 0
	ud.MoveProgressFrame = frame()
	ud.ActionResetFrame = frame()
}

func (obj *Object) ClearActionStack() { // aka nox_xxx_monsterClearActionStack_50A3A0
	if obj.Class().Has(object.ClassMonster) {
		for !aiStackEmptyAndIdle(obj) {
			obj.MonsterPopAction()
		}
	}
}

func (obj *Object) MonsterActionIsScheduled(act ai.ActionType) bool { // nox_xxx_monsterIsActionScheduled_50A090
	return obj.UpdateDataMonster().HasScheduledAction(act)
}

func (obj *Object) MonsterPushAction(act ai.ActionType, args ...any) *AIStackItem { // aka nox_xxx_monsterPushAction_50A260
	st := obj.MonsterPushActionImpl(act, "go", 0)
	st.SetArgs(args...)
	return st
}

func (obj *Object) MonsterPushActionImpl(act ai.ActionType, file string, line int) *AIStackItem {
	return obj.monsterPushActionWithCancel50A260(act, file, line, nil)
}

func (obj *Object) monsterPushActionWithCancel50A260(act ai.ActionType, file string, line int, cancelAction func(ai.ActionType) func(*Object)) *AIStackItem {
	return obj.monsterPushActionWithReset50A260(act, file, line, cancelAction, nil)
}

func (obj *Object) monsterPushActionWithReset50A260(act ai.ActionType, file string, line int, cancelAction func(ai.ActionType) func(*Object), reset func()) *AIStackItem {
	if !obj.Class().Has(object.ClassMonster) {
		return nil
	}
	s := obj.Server()
	ud := obj.UpdateDataMonster()
	if int(ud.AIStackIndex) >= len(ud.AIStack)-1 {
		return nil
	}
	if cur := ud.AIStackHead(); cur == nil {
		ud.AIStackIndex = -1
	} else {
		if ai.ActionType(ud.AIStack[0].Action) == ai.ACTION_DEAD && act != ai.ACTION_DYING {
			return nil
		}
		if curAct := cur.Type(); curAct == ai.ACTION_IDLE && ud.AIStackIndex == 0 {
			ud.AIStackIndex = -1
		} else if !curAct.IsCondition() && cur.Started != 0 {
			if cancelAction != nil {
				if cancel := cancelAction(curAct); cancel != nil {
					cancel(obj)
				}
			} else if a := GetAIAction(curAct); a != nil {
				a.Cancel(obj)
			}
		}
	}
	ud.AIStackIndex++
	// Original 0050A30F/0050A311 overwrite only the action and start flag.
	// Arguments in a reused slot survive until the caller explicitly sets them.
	ud.AIStack[ud.AIStackIndex].Action = uint32(act)
	ud.AIStack[ud.AIStackIndex].Started = 0
	if reset == nil {
		obj.MonsterActionReset()
	} else {
		reset()
	}
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%d: PushActionStack( %s(#%d), %s ), result: (%s:%d)\n", s.Frame(), obj, obj.NetCode, act, file, line)
	}
	s.AI.StackChanged = true
	return ud.AIStackHead()
}

func (obj *Object) MonsterPopAction() int {
	s := obj.Server()
	ud := obj.UpdateDataMonster()
	return obj.monsterPopActionRecord50A160(s, ud, nil, obj.MonsterActionReset)
}

func (obj *Object) monsterPopActionRecord50A160(s *Server, ud *MonsterUpdateData, endAction func(ai.ActionType) func(*Object), reset func()) int {
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		typ := ud.AIStackHead().Type()
		ai.Log.Printf("%d: PopActionStack( %s(#%d) ) = %s@%d:\n", s.Frame(), obj, obj.NetCode, typ, ud.AIStackIndex)
	}
	if cur := ud.AIStackHead(); cur != nil {
		if act := cur.Type(); !act.IsCondition() && cur.Started != 0 {
			if endAction != nil {
				if end := endAction(act); end != nil {
					end(obj)
				}
			} else if a := GetAIAction(act); a != nil {
				a.End(obj)
			}
		}
	}
	s.AI.StackChanged = true
	// pop action
	ud.AIStackIndex--
	// pop related conditions (if any)
	for ; ud.AIStackIndex >= 0; ud.AIStackIndex-- {
		cur := &ud.AIStack[ud.AIStackIndex]
		if !cur.Type().IsCondition() {
			break
		}
	}
	reset()
	si := ud.AIStackIndex
	if si < 0 {
		ud.AIStackIndex = 0
		ud.AIStack[0].Action = 0
	}
	return int(si)
}

func (obj *Object) MonsterIsInjured() bool {
	return obj.UpdateDataMonster().StatusFlags.Has(object.MonStatusInjured)
}

func (obj *Object) MonsterLookAtDamager() bool {
	_ = obj.UpdateDataMonster()
	return obj.MonsterLookAtDamager5466B0(MonsterReactiveRuntime545DA0{
		Push: func(unit *Object, action ai.ActionType) *AIStackItem { return unit.MonsterPushAction(action) },
	})
}

func (obj *Object) MonsterCancelDurSpell(exp spell.ID) {
	if act := obj.UpdateDataMonster().AIStackHead(); act.Type() == ai.ACTION_CAST_DURATION_SPELL {
		if spell.ID(act.ArgU32(0)) == exp {
			obj.MonsterPopAction()
		}
	}
}

func (obj *Object) ReactToRecentDamage_545E60() int {
	s := obj.Server()

	update := obj.UpdateDataMonster()
	damageFrame := obj.DamageFrame
	if update.HandledDamageFrame >= damageFrame || s.Frame()-damageFrame >= s.SecToFrames(10) {
		return 0
	}
	update.HandledDamageFrame = damageFrame
	if obj.DamageSource != nil {
		if attacker := obj.DamageSource.GetOwnerUnit(); attacker != nil {
			if !s.IsEnemyTo(obj, attacker) {
				return 0
			}
			canInteract := s.CanInteract(obj, attacker, 0)
			if s.IsPlant(obj) {
				if !canInteract {
					return 0
				}
				obj.MonsterPushAction(ai.DEPENDENCY_ENEMY_CLOSER_THAN, float32(update.SightRange)*1.05)
			} else {
				obj.MonsterPushAction(ai.DEPENDENCY_UNDER_ATTACK, s.Frame())
			}
			obj.MonsterPushAction(ai.ACTION_FIGHT, attacker.Pos(), s.Frame())
			if !canInteract {
				obj.MonsterPushAction(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				if obj.Nox_xxx_monsterCanAttackAtWill_534390() {
					obj.MonsterPushAction(ai.DEPENDENCY_NO_INTERESTING_SOUND)
				}
				obj.MonsterPushAction(ai.ACTION_MOVE_TO, attacker.Pos(), 0)
			}
			return 1
		}
	}
	if !obj.UpdateDataMonster().HasAction(ai.ACTION_ROAM) {
		obj.MonsterPushAction(ai.DEPENDENCY_TIME, s.SecToFrames(5))
		obj.MonsterPushAction(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
		if obj.Nox_xxx_monsterCanAttackAtWill_534390() {
			obj.MonsterPushAction(ai.DEPENDENCY_NO_INTERESTING_SOUND)
		}
		obj.MonsterPushAction(ai.ACTION_ROAM, 0, 0, -128)
	}
	return 0
}

func (s *Server) EnemyAggroYyy(obj *Object, r float32) *Object {
	return s.EnemyAggroXxx(obj, r, r)
}

func (s *Server) EnemyAggroXxx(self *Object, r, max float32) *Object {
	var (
		found    *Object
		min      = max
		someFlag = false
	)
	s.Map.EachObjInCircle(self.Pos(), r, func(it *Object) bool {
		if self == it {
			return true
		}
		if !it.Class().HasAny(object.ClassMonsterGenerator | object.MaskUnits) {
			return true
		}
		if !s.IsEnemyTo(self, it) {
			return true
		}
		if it.Flags().HasAny(object.FlagDead) {
			return true
		}
		if !s.CanInteract(self, it, 0) {
			return true
		}
		vec := it.Pos().Sub(self.Pos())
		dist := float32(math.Sqrt(float64(vec.X*vec.X+vec.Y*vec.Y)) + 0.001)
		dv := self.Direction1.Vec()
		if !someFlag || vec.Y/dist*dv.Y+vec.X/dist*dv.X > 0.5 {
			dist2 := dist
			if it.HasEnchant(ENCHANT_VILLAIN) {
				dist2 /= 3
			}
			if dist2 < min {
				min = dist2
				found = it
			}
		}
		return true
	})
	return found
}
