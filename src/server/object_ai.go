package server

import (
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
		if spell.ID((*monsterCastOperands5413B0)(act).spellID()) == exp {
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

// FindVisibleEnemy_5335D0 uses the search radius as the initial distance score.
// GAME.EXE 005335F1 stores this bound before the circular map query.
func (s *Server) FindVisibleEnemy_5335D0(searcher *Object, searchRadius float32) *Object {
	return s.findVisibleEnemyInCircle_533460(searcher, searchRadius, searchRadius)
}

// Deprecated: Use FindVisibleEnemy_5335D0.
func (s *Server) EnemyAggroYyy(searcher *Object, searchRadius float32) *Object {
	return s.FindVisibleEnemy_5335D0(searcher, searchRadius)
}

// Deprecated: Use FindVisibleEnemy_5335D0 or FindPixieTarget_533570 for their original search rules.
func (s *Server) EnemyAggroXxx(searcher *Object, searchRadius, initialDistanceScore float32) *Object {
	return s.findVisibleEnemyInCircle_533460(searcher, searchRadius, initialDistanceScore)
}

func (s *Server) findVisibleEnemyInCircle_533460(searcher *Object, searchRadius, initialDistanceScore float32) *Object {
	const (
		distanceBias_583B28  = float64(float32(0.001))     // GAME.EXE 005334E3.
		villainWeight_583BF4 = float64(float32(1.0 / 3.0)) // GAME.EXE 0053353D.
	)
	add, mul, spill := pointOnLineAddChop53_57C8A0, pointOnLineMulChop53_57C8A0, pointOnLineSpill57C8A0
	var bestTarget *Object                    // PE32 00833C44, saved at 00533556.
	bestDistanceScore := initialDistanceScore // PE32 00833C40, saved at 00533550.
	// Both original search entries clear the facing requirement at 00833C4C.
	s.Map.EachObjInCircle(searcher.Pos(), searchRadius, func(candidate *Object) bool {
		if candidate == searcher {
			return true
		}
		if !candidate.Class().HasAny(object.ClassMonsterGenerator | object.MaskUnits) {
			return true
		}
		if !s.IsEnemyTo(searcher, candidate) {
			return true
		}
		if candidate.Flags().HasAny(object.FlagDead) {
			return true
		}
		if !s.CanInteract(searcher, candidate, 0) {
			return true
		}
		// 005334BD stores X. 005334C7 keeps Y in the FPU and also stores a copy.
		deltaX := float64(spill(add(float64(candidate.WorldPosition.X), -float64(searcher.WorldPosition.X))))
		deltaY := add(float64(candidate.WorldPosition.Y), -float64(searcher.WorldPosition.Y))
		distanceSquared := add(mul(deltaY, float64(spill(deltaY))), mul(deltaX, deltaX))
		distance := float64(spill(monsterMoveForceSqrtChop53_50D50C(distanceSquared))) // 00419AF0.
		distanceScore := float64(spill(add(distance, distanceBias_583B28)))
		if candidate.HasEnchant(ENCHANT_VILLAIN) {
			distanceScore = mul(distanceScore, villainWeight_583BF4)
		}
		// 00533543 compares the retained score before storing the new bound.
		if !(distanceScore >= float64(bestDistanceScore)) {
			bestDistanceScore = spill(distanceScore)
			bestTarget = candidate
		}
		return true
	})
	return bestTarget
}
