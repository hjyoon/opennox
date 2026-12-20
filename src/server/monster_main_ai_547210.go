package server

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

const (
	monsterMainPassiveAggressionLimit547210 = float32(0.079999998)
	monsterMainActiveAggressionLimit547210  = float32(0.33000001)
	monsterMainAttackAtWillAggression547210 = float32(0.66000003)
)

func monsterMainCanAcquireEnemy547210(aggression float32) bool {
	return aggression > monsterMainActiveAggressionLimit547210 &&
		(aggression < monsterMainAttackAtWillAggression547210 ||
			aggression > monsterMainAttackAtWillAggression547210)
}

type MonsterMainRuntime547210 struct {
	AudioEvent         func(id uint32, unit *Object)
	ScriptCallback     func(block *ScriptCallback, caller, trigger *Object, event ScriptEventType)
	GUICursorActive    func() bool
	FindObjectAtCursor func(player *Object) *Object
	RandomInt          func(min, max int) int
	RandomFloat        func(min, max float32) float64
	EnemyAggro         func(unit *Object, radius float32) *Object
	TraceRay           func(from, to types.Pointf, flags MapTraceFlags) bool
	TraceObstacles     func(unit *Object, from, to types.Pointf) bool
	TileAt             func(pos types.Pointf) int
	SearchEdible       func(unit *Object, radius float32) *Object
	SearchWeapon       func(unit *Object, radius float32) *Object
	PlaceInventory     func(owner, item *Object, reportPickup, reportEquip int) bool // GAME.EXE 00547BC5 calls 004F36F0.
	UseByNetCode       func(owner, item *Object) int32
	Distance           func(unit, target *Object) float64
	CastSpell          func(id int32, unit *Object, arg *SpellAcceptArg)
	TestShield         func(unit *Object) int
	guardStimulusDone  bool // the entry prefix already performed this tick's GUARD probe
}

// MonsterMainNative547210 runs GAME.EXE 00547210 with no optional services.
// It returns false when a reachable branch needs a service absent from this
// runtime. The production legacy wrapper supplies the complete service set.
func (s *Server) MonsterMainNative547210(unit *Object) bool {
	return s.MonsterMainNativeRuntime547210(unit, MonsterMainRuntime547210{})
}

func (s *Server) MonsterMainNativeRuntime547210(unit *Object, runtime MonsterMainRuntime547210) bool {
	if unit == nil || unit.UpdateData == nil || !unit.ObjClass.Has(object.ClassMonster) {
		return false
	}
	update := unit.UpdateDataMonster()
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) {
		return false
	}
	head := update.AIStackHead()
	if (head.Type() == ai.ACTION_IDLE || head.Type() == ai.ACTION_GUARD) &&
		(byte(s.Frame())+byte(unit.NetCode)-byte(update.ActionResetFrame))&0xf != 0 {
		return true
	}
	for i := int(update.AIStackIndex) - 1; i >= 0; i-- {
		if update.AIStack[i].Type() == ai.DEPENDENCY_UNINTERRUPTABLE {
			return true
		}
	}
	if unit.ObjFlags.Has(object.FlagDead) {
		return true
	}
	// The entry prefix retains this pointer across conversation, confusion and
	// inversion callbacks; the fear sound entry itself is loaded later.
	soundSet := update.SoundSet
	if (runtime.GUICursorActive == nil || runtime.FindObjectAtCursor == nil) &&
		!s.monsterMainConversationImpossible547210(unit, update) {
		return false
	}
	if s.monsterMainConversation547210(unit, update, soundSet, runtime) {
		return true
	}
	head, handled := s.monsterMainReactToEnchantments_5473EA(unit, head, soundSet, runtime)
	if handled {
		return true
	}
	s.monsterMainGuardEnemyStimulus547210(unit, update, runtime)
	runtime.guardStimulusDone = true
	// Missing services are not evidence that an optional Blink was skipped.
	// The production runtime binds both; incomplete callers remain conservative.
	if update.StatusFlags.Has(object.MonStatusCanCastSpells) && update.SpellFlags[spell.SPELL_BLINK] != 0 &&
		!unit.HasEnchant(ENCHANT_ANTI_MAGIC) &&
		(runtime.CastSpell == nil || runtime.RandomInt == nil && s.Rand.Logic == nil) {
		return false
	}
	if s.monsterMainThreatFlee547210(unit, update, soundSet, runtime) {
		return true
	}
	if s.monsterMainHealthRetreat547210(unit, update, soundSet, runtime) {
		return true
	}
	if !monsterMainBlockServicesAvailable547210(unit, update, head, runtime) {
		return false
	}
	if s.monsterMainBlock547210(unit, update, head, runtime) {
		return true
	}
	if !s.monsterMainDodgeServicesAvailable547210(unit, update, runtime) {
		return false
	}
	if s.monsterMainDodge547210(unit, update, runtime) {
		return true
	}
	return s.monsterMainProgressTail547210(unit, update, head, runtime)
}

// GAME.EXE 005473EA–005474CE (PE32 0x1473EA–0x1474CE) checks confusion,
// inversion and fear before Guard. The confusion check reads the live stack
// through 0050A0D0. Its first push replaces the head retained for later phases.
func (s *Server) monsterMainReactToEnchantments_5473EA(unit *Object, head *AIStackItem, soundSet unsafe.Pointer, runtime MonsterMainRuntime547210) (*AIStackItem, bool) {
	if unit.HasEnchant(ENCHANT_CONFUSED) && !unit.UpdateDataMonster().HasAction(ai.ACTION_CONFUSED) {
		head = unit.MonsterPushAction(ai.DEPENDENCY_IS_ENCHANTED, uint32(ENCHANT_CONFUSED))
		unit.MonsterPushAction(ai.ACTION_CONFUSED)
	}
	if !unit.HasEnchant(ENCHANT_ANTI_MAGIC) && s.MonsterCastInversion5408D0(unit) {
		return head, true
	}
	return head, monsterMainFear547210(unit, soundSet, runtime)
}

// monsterMainStableWithFood547210 supplies the final periodic food check from
// GAME.EXE 00547B88 after a native classifier has proved that every earlier
// state-changing branch was either handled or inactive for this tick.
func (s *Server) monsterMainStableWithFood547210(
	unit *Object,
	update *MonsterUpdateData,
	runtime MonsterMainRuntime547210,
	stable bool,
) bool {
	if !stable {
		return false
	}
	return s.monsterMainEatNearbyFood547210(unit, update, runtime)
}

// monsterMainEatNearbyFood547210 returns whether the final branch is fully
// handled. Missing hooks on a due food-search tick must leave the state to a
// caller that can run the legacy branch instead of silently swallowing it.
func (s *Server) monsterMainEatNearbyFood547210(
	unit *Object,
	update *MonsterUpdateData,
	runtime MonsterMainRuntime547210,
) bool {
	// 00534440 reads live aggression and treats unordered (NaN) as passive.
	// No FLEE, RETREAT, MASTER or FRUSTRATED gate exists in this final branch.
	if unit == nil || update == nil || unit.UpdateData == nil ||
		!(unit.UpdateDataMonster().Aggression >= monsterMainPassiveAggressionLimit547210) ||
		unit.HealthData == nil || unit.HealthData.Max == 0 || unit.HealthData.Cur >= unit.HealthData.Max ||
		byte(s.Frame())&0xf != 0 {
		return true
	}
	if runtime.SearchEdible == nil || runtime.PlaceInventory == nil {
		return false
	}
	food := runtime.SearchEdible(unit, 75)
	if food == nil {
		return true
	}
	runtime.PlaceInventory(unit, food, 1, 1)
	// The subclass byte is loaded after placement, whose result is ignored.
	if byte(food.ObjSubClass)&0x90 != 0 {
		if runtime.UseByNetCode == nil {
			return false
		}
		runtime.UseByNetCode(unit, food)
	}
	return true
}

// monsterMainConversation547210 restores the co-op under-cursor transition at
// GAME.EXE 00547287..005473E9. It runs before every buff, combat, retreat, and
// ambient branch in monster main AI.
func (s *Server) monsterMainConversation547210(unit *Object, update *MonsterUpdateData, soundSet unsafe.Pointer, runtime MonsterMainRuntime547210) bool {
	if !noxflags.HasGame(noxflags.GameModeCoop) ||
		runtime.GUICursorActive == nil || runtime.GUICursorActive() ||
		unit.XStatusFlags&0x10 == 0 || update.HasAction(ai.ACTION_WAIT_RELATIVE) {
		return false
	}
	host := s.Players.HostUnit()
	if host == nil || host.ObjFlags.Has(object.FlagNoUpdate) ||
		host.UpdateData == nil || !host.ObjClass.Has(object.ClassPlayer) {
		return false
	}
	hostUpdate := host.UpdateDataPlayer()
	player := hostUpdate.Player
	if player == nil {
		return false
	}
	if !monsterCursorWithinConversationRadius_5472F9(player.CursorVec, unit.WorldPosition) ||
		runtime.FindObjectAtCursor == nil || runtime.FindObjectAtCursor(host) != unit {
		return false
	}

	unit.PreviousPosition = unit.WorldPosition
	unit.HorizontalVelocity = types.Pointf{}
	unit.MovementForce = types.Pointf{}
	unit.ExternalAccel = types.Pointf{}
	unit.MonsterPushAction(ai.DEPENDENCY_NOT_MOVED)
	unit.MonsterPushAction(ai.ACTION_WAIT_RELATIVE, s.TickRate())
	unit.MonsterPushAction(ai.DEPENDENCY_UNDER_CURSOR)
	unit.MonsterPushAction(ai.ACTION_WAIT_RELATIVE, 999999)
	// 005473A6 reloads the host after pushing FACE_OBJECT.
	if face := unit.MonsterPushAction(ai.ACTION_FACE_OBJECT); face != nil {
		face.SetArgs(s.Players.HostUnit())
	}

	if runtime.AudioEvent != nil && soundSet != nil && hostUpdate.TradeSession == nil && hostUpdate.DialogWith == nil {
		runtime.AudioEvent(*(*uint32)(unsafe.Add(soundSet, 4)), unit)
	}
	return true
}

func monsterCursorWithinConversationRadius_5472F9(cursor image.Point, position types.Pointf) bool {
	// FILD reads signed dwords; each arithmetic instruction uses startup PC53/ToZero.
	dx := objectForceSub53_52DF80(float64(int32(cursor.X)), objectForceMemory32_52DF80(position.X))
	dy := objectForceSub53_52DF80(float64(int32(cursor.Y)), objectForceMemory32_52DF80(position.Y))
	distanceSquared := objectForceAdd53_52DF80(objectForceMul53_52DF80(dx, dx), objectForceMul53_52DF80(dy, dy))
	// The x87 C0 test accepts distances below 100 and unordered comparisons.
	return !(distanceSquared >= 100)
}

// monsterMainPassiveRetreatStackNoop547210 handles the non-moving action
// temporarily placed above a low-aggression RETREAT action (most commonly the
// WAIT inserted when ROAM cannot find a waypoint). In 00547210, aggression
// below 0.08 disables threat and food reactions, while the retained RETREAT
// entry suppresses a duplicate retreat. Moving heads are left to the tracking
// routine above because they also update the movement checkpoint frame and position.
func (s *Server) monsterMainPassiveRetreatStackNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex < 0 || !update.HasAction(ai.ACTION_RETREAT) ||
		unit.Buffs != 0 || update.Aggression >= monsterMainPassiveAggressionLimit547210 ||
		update.StatusFlags.HasAny(object.MonStatusCanCastSpells|object.MonStatusCanBlock|object.MonStatusBot) ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		!s.monsterMainConversationImpossible547210(unit, update) {
		return false
	}
	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) &&
		(update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0) {
		return false
	}
	switch update.AIStackHead().Type() {
	case ai.ACTION_MOVE_TO, ai.ACTION_FAR_MOVE_TO, ai.ACTION_MOVE_TO_HOME, ai.ACTION_ROAM, ai.ACTION_FLEE:
		return false
	default:
		return true
	}
}

// monsterMainPassiveRetreatRoamTracking547210 covers the moving action placed
// above RETREAT and its food dependencies by 005455E0. Aggression below 0.08
// suppresses the enemy, food-use, and sound branches in 00547210; an existing
// RETREAT action suppresses another retreat transition. The only remaining
// work before the action update is the original movement-progress bookkeeping.
func (s *Server) monsterMainPassiveRetreatRoamTracking547210(unit *Object, update *MonsterUpdateData) bool {
	return s.monsterMainPassiveRetreatRoamTrackingRuntime547210(unit, update, MonsterMainRuntime547210{})
}

func (s *Server) monsterMainPassiveRetreatRoamTrackingRuntime547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if update.AIStackIndex < 0 || !update.HasAction(ai.ACTION_RETREAT) ||
		unit.Buffs != 0 || update.Aggression >= monsterMainPassiveAggressionLimit547210 ||
		update.StatusFlags.HasAny(object.MonStatusCanCastSpells|object.MonStatusCanBlock|object.MonStatusBot) ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		!unit.ObjFlags.Has(object.FlagEnabled) || unit.ObjFlags.Has(object.FlagDestroyed) ||
		!s.monsterMainConversationImpossible547210(unit, update) {
		return false
	}
	switch update.AIStackHead().Type() {
	case ai.ACTION_MOVE_TO, ai.ACTION_FAR_MOVE_TO, ai.ACTION_MOVE_TO_HOME, ai.ACTION_ROAM, ai.ACTION_FLEE:
	default:
		return false
	}
	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) &&
		(update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0) {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Cur < health.Baseline {
		return false
	}
	dx := float64(math.Float32frombits(update.MoveProgressXBits)) - float64(unit.WorldPosition.X)
	dy := float64(math.Float32frombits(update.MoveProgressYBits)) - float64(unit.WorldPosition.Y)
	if dx*dx+dy*dy > 225.0 {
		update.MoveProgressFrame = s.Frame()
		update.MoveProgressXBits = math.Float32bits(unit.WorldPosition.X)
		update.MoveProgressYBits = math.Float32bits(unit.WorldPosition.Y)
		return true
	}
	if s.Frame()-update.MoveProgressFrame <= s.TickRate()/2 {
		return true
	}
	return s.monsterMainFrustrated547210(unit, update, runtime)
}

// monsterMainFrustrated547210 restores the stalled-movement branch at
// GAME.EXE 00547A4B..00547B57. It keeps the original RNG order and delegates
// the optional lateral dodge to the native-pointer implementation below.
func (s *Server) monsterMainFrustrated547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if runtime.TileAt == nil ||
		(runtime.RandomInt == nil || runtime.RandomFloat == nil) && s.Rand.Logic == nil {
		return false
	}

	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%d: %s(#%d) FRUSTRATED\n", s.Frame(), unit, unit.NetCode)
	}
	update.StatusFlags |= object.MonStatusFrustrated
	// 0050A0D0 reloads the unit's live update record. Only the progress
	// counters and status bit below belong to the entry-cached record.
	if unit.UpdateDataMonster().HasAction(ai.ACTION_RETREAT) || unit.UpdateDataMonster().HasAction(ai.ACTION_RETREAT_TO_MASTER) ||
		unit.UpdateDataMonster().HasAction(ai.ACTION_FLEE) {
		update.MoveAttemptFrame = s.Frame()
	}

	if unit.UpdateDataMonster().HasAction(ai.ACTION_FIGHT) {
		s.monsterMainCheckDodgeables547C50(unit, runtime)
	} else if s.monsterMainRandomInt547210(runtime, 0, 100) >= 33 ||
		!s.monsterMainCheckDodgeables547C50(unit, runtime) {
		if wait := unit.MonsterPushAction(ai.ACTION_WAIT); wait != nil {
			// The original push precedes both the FPS read and duration RNG;
			// failed pushes consume no duration RNG. The upper bound remains
			// a signed 32-bit argument, and the frame is read after the RNG.
			fps := s.TickRate()
			duration := s.monsterMainRandomInt547210(runtime, int(fps>>1), int(int32(2*fps)))
			wait.SetArgs(s.Frame() + uint32(duration))
		}
	}
	update.MoveProgressFrame = s.Frame()
	update.MoveProgressXBits = math.Float32bits(unit.WorldPosition.X)
	update.MoveProgressYBits = math.Float32bits(unit.WorldPosition.Y)
	return true
}

func (s *Server) monsterMainRandomInt547210(runtime MonsterMainRuntime547210, min, max int) int {
	if runtime.RandomInt != nil {
		return runtime.RandomInt(min, max)
	}
	return s.Rand.Logic.IntClamp(min, max)
}

func (s *Server) monsterMainRandomFloat547210(runtime MonsterMainRuntime547210, min, max float32) float64 {
	if runtime.RandomFloat != nil {
		return runtime.RandomFloat(min, max)
	}
	return logicRandomFloat416030(s.Rand.Logic, min, max)
}

// monsterMainCheckDodgeables547C50 is GAME.EXE 00547C50. Despite the legacy
// name, it probes up to five random lateral destinations and schedules a
// one-second DODGE when walls, objects, and lava all permit the move.
func (s *Server) monsterMainCheckDodgeables547C50(unit *Object, runtime MonsterMainRuntime547210) bool {
	trace := runtime.TraceRay
	if trace == nil {
		trace = s.MapTraceRay
	}
	obstacles := runtime.TraceObstacles
	if obstacles == nil {
		obstacles = s.MapTraceObstacles
	}
	return unit.MonsterCheckDodgeablesNative547C50(
		func(min, max float32) float64 { return s.monsterMainRandomFloat547210(runtime, min, max) },
		func(min, max int) int { return s.monsterMainRandomInt547210(runtime, min, max) },
		func(ray *[4]float32, flags uint32) int {
			if trace(types.Ptf(ray[0], ray[1]), types.Ptf(ray[2], ray[3]), MapTraceFlags(flags)) {
				return 1
			}
			return 0
		},
		func(obj *Object, ray *[4]float32) int {
			if obstacles(obj, types.Ptf(ray[0], ray[1]), types.Ptf(ray[2], ray[3])) {
				return 1
			}
			return 0
		},
		func(point *types.Pointf) int { return runtime.TileAt(*point) },
		func(obj *Object) int { return obj.MonsterPopAction() },
		func(obj *Object, action ai.ActionType) *AIStackItem { return obj.MonsterPushAction(action) },
		s.Frame, s.TickRate,
	) != 0
}

// monsterMainRetreat547210 ports the low-aggression, unbuffed portion of the
// retreat transition at GAME.EXE 00547210. Low aggression suppresses the
// earlier enemy and flee branches; rejecting casters and all buffs suppresses
// the remaining pre-retreat spell, confusion, and fear transitions. The
// original retreat gate is independent of the current stack head, so scripted
// movement stacks are eligible too.
func (s *Server) monsterMainRetreat547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if unit.Buffs != 0 || update.StatusFlags.Has(object.MonStatusCanCastSpells) ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression >= monsterMainPassiveAggressionLimit547210 ||
		unit.HealthData == nil || unit.HealthData.Max == 0 || unit.BaseMovementSpeed < 0.0099999998 ||
		s.Frame()-update.MoveAttemptFrame < 3*s.TickRate() ||
		update.HasAction(ai.ACTION_FLEE) || update.HasAction(ai.ACTION_RETREAT) ||
		update.HasAction(ai.ACTION_RETREAT_TO_MASTER) ||
		float64(unit.HealthData.Cur)/float64(unit.HealthData.Max) > float64(update.RetreatLevel) {
		return false
	}
	s.monsterMainApplyRetreat547210(unit, update, runtime)
	return true
}

func (s *Server) monsterMainApplyRetreat547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) {
	s.monsterMainPopAttackActions5471B0(unit)
	unit.MonsterPushAction(ai.DEPENDENCY_NOT_CORNERED)
	retreat := ai.ACTION_RETREAT
	if noxflags.HasGame(noxflags.GameModeCoop) &&
		(update.StatusFlags.Has(object.MonStatusSummoned) || unit.ObjSubClass.AsMonster().Has(object.MonsterMonitor)) {
		retreat = ai.ACTION_RETREAT_TO_MASTER
	}
	unit.MonsterPushAction(retreat)
	if runtime.AudioEvent != nil && update.SoundSet != nil {
		runtime.AudioEvent(*(*uint32)(unsafe.Add(update.SoundSet, 13*4)), unit)
	}
	if runtime.ScriptCallback != nil {
		runtime.ScriptCallback(&update.ScriptRetreat, nil, unit, NoxEventMonsterRetreat)
	}
}

// monsterMainPopAttackActions5471B0 is the pointer-safe form of GAME.EXE
// 005471B0. MonsterPopAction also removes the dependency entries belonging to
// a popped attack, matching the original action-stack routine it calls.
func (s *Server) monsterMainPopAttackActions5471B0(unit *Object) {
	unit.MonsterPopAttackActionsNative5471B0(func(unit *Object) int { return unit.MonsterPopAction() })
}

// monsterMainActiveCombatStable547210 covers the ordinary combat state of an
// aggression-above-0.33 melee monster. GAME.EXE sends both its 0.33..0.66
// tactical range and its above-0.66 attack-at-will range through the same
// remaining main-AI branches. MonStatusInjured is observed by the outer
// 0050A5C0 update before this call and cleared after the action update;
// 00547210 itself does not branch on it. Sight selection runs before main AI,
// while IDLE/FIGHT and the attack action handlers run after it. With a zero
// FleeRange and no spell, shield, dodge, bot, buff, or eligible retreat,
// 00547210 only performs movement-progress bookkeeping and its final food
// search.
func (s *Server) monsterMainActiveCombatStable547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) ||
		!unit.ObjFlags.Has(object.FlagEnabled) || unit.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		unit.Buffs != 0 || update.CurrentEnemy == nil || update.MonsterDef == nil ||
		update.StatusFlags&^(object.MonStatusAlert|object.MonStatusRunning|object.MonStatusInjured) != 0 ||
		update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression <= monsterMainActiveAggressionLimit547210 ||
		update.FleeRange != 0 {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Max == 0 ||
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}

	head := update.AIStackHead().Type()
	s.monsterMainGuardEnemyStimulus547210(unit, update, runtime)
	switch head {
	case ai.ACTION_MOVE_TO, ai.ACTION_FAR_MOVE_TO, ai.ACTION_MOVE_TO_HOME, ai.ACTION_ROAM, ai.ACTION_FLEE:
		dx := float64(math.Float32frombits(update.MoveProgressXBits)) - float64(unit.WorldPosition.X)
		dy := float64(math.Float32frombits(update.MoveProgressYBits)) - float64(unit.WorldPosition.Y)
		if dx*dx+dy*dy > 225.0 {
			update.MoveProgressFrame = s.Frame()
			update.MoveProgressXBits = math.Float32bits(unit.WorldPosition.X)
			update.MoveProgressYBits = math.Float32bits(unit.WorldPosition.Y)
			return true
		}
		if s.Frame()-update.MoveProgressFrame <= s.TickRate()/2 {
			return true
		}
		return s.monsterMainFrustrated547210(unit, update, runtime)
	default:
		return true
	}
}

// monsterMainGuardEnemyStimulus547210 is GAME.EXE 005474CF–00547566
// (PE32 0x1474CF–0x147566).
// A GUARD retained below another action probes for a nearby enemy every 16th
// frame while FIGHT is absent. A unit result produces the same one-tick
// stimulus as a real hit and records CurrentEnemy as its source.
func (s *Server) monsterMainGuardEnemyStimulus547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) {
	if runtime.guardStimulusDone || unit == nil || unit.UpdateData == nil || update == nil || byte(s.Frame())&0xf != 0 {
		return
	}
	// The original calls the aggression and action services on the live
	// record, but writes the hit stimulus through MainAI's entry-cached record.
	live := unit.UpdateDataMonster()
	liveHead := live.AIStackHead()
	if liveHead == nil {
		return
	}
	if !monsterMainCanAcquireEnemy547210(live.Aggression) || !live.HasAction(ai.ACTION_GUARD) ||
		liveHead.Type() == ai.ACTION_GUARD || live.HasAction(ai.ACTION_FIGHT) {
		return
	}
	findVisibleEnemy := runtime.EnemyAggro
	if findVisibleEnemy == nil {
		findVisibleEnemy = s.FindVisibleEnemy_5335D0
	}
	const guardEnemySearchRadius_547522 = 100 // GAME.EXE 00547528 calls the visible enemy search.
	if target := findVisibleEnemy(unit, guardEnemySearchRadius_547522); target != nil && target.ObjClass.HasAny(object.MaskUnits) {
		update.StatusFlags |= object.MonStatusInjured
		unit.DamageSource = update.CurrentEnemy
		unit.DamageType = uint32(object.DamageImpact)
		unit.DamageFrame = s.Frame()
	}
}

// monsterMainActiveStable547210 covers every aggression-above-0.33 state used
// by ordinary hostile monsters as well as the Con01A AirshipCaptain and Wiz01A
// Horvath. The original function can only change these observed states through
// its aggression-gated 16-frame enemy scan, spell inversion, low-health
// retreat, shield/dodge response, movement frustration, or final food search.
// Each earlier predicate is either reproduced or rejected before this routine
// reports the remaining tick as stable.
//
// The under-cursor conversation gate has already run immediately before this
// routine. Co-op conversation-capable monsters therefore require the live
// cursor callbacks so a missing test hook can never be mistaken for a proved
// no-op.
func (s *Server) monsterMainActiveStable547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) ||
		!unit.ObjFlags.Has(object.FlagEnabled) || unit.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		unit.Buffs != 0 || unit.HasEnchant(ENCHANT_CONFUSED) || unit.HasEnchant(ENCHANT_AFRAID) ||
		update.CurrentEnemy != nil || update.MonsterDef == nil || update.StatusFlags.Has(object.MonStatusBot) ||
		update.Aggression <= monsterMainActiveAggressionLimit547210 {
		return false
	}
	if noxflags.HasGame(noxflags.GameModeCoop) && unit.XStatusFlags&0x10 != 0 &&
		(runtime.GUICursorActive == nil || runtime.FindObjectAtCursor == nil) {
		return false
	}

	head := update.AIStackHead().Type()
	s.monsterMainGuardEnemyStimulus547210(unit, update, runtime)
	if update.StatusFlags.Has(object.MonStatusCanCastSpells) && s.monsterMainInversionCanAct547210(unit, update) {
		return false
	}

	health := unit.HealthData
	if health == nil {
		return false
	}
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		s.monsterMainApplyRetreat547210(unit, update, runtime)
		return true
	}

	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) {
		if update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0 {
			return false
		}
	} else if update.StatusFlags.Has(object.MonStatusCanBlock) {
		return false
	}
	if noxflags.HasGame(noxflags.GameModeCoop) &&
		update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 &&
		s.monsterMainHasNearbyMissile547210(unit, 100) {
		return false
	}

	switch head {
	case ai.ACTION_MOVE_TO, ai.ACTION_FAR_MOVE_TO, ai.ACTION_MOVE_TO_HOME, ai.ACTION_ROAM, ai.ACTION_FLEE:
		dx := float64(math.Float32frombits(update.MoveProgressXBits)) - float64(unit.WorldPosition.X)
		dy := float64(math.Float32frombits(update.MoveProgressYBits)) - float64(unit.WorldPosition.Y)
		if dx*dx+dy*dy > 225.0 {
			update.MoveProgressFrame = s.Frame()
			update.MoveProgressXBits = math.Float32bits(unit.WorldPosition.X)
			update.MoveProgressYBits = math.Float32bits(unit.WorldPosition.Y)
			return true
		}
		return s.Frame()-update.MoveProgressFrame <= s.TickRate()/2
	default:
		return true
	}
}

// monsterMainPassiveCasterNoop547210 covers the low-aggression IDLE/GUARD
// state used by War01A's Wizard2. In GAME.EXE 00547210, a caster in this
// state can still react to a targeted magic missile through 005408D0 even
// though every ordinary combat and food-search branch is disabled by its
// aggression. Keep that inversion test exact and conservatively reject every
// other state-changing branch before declaring the tick a no-op.
func (s *Server) monsterMainPassiveCasterNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 ||
		(update.AIStack[0].Type() != ai.ACTION_IDLE && update.AIStack[0].Type() != ai.ACTION_GUARD) ||
		unit.HasEnchant(ENCHANT_CONFUSED) || unit.HasEnchant(ENCHANT_AFRAID) ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression >= monsterMainPassiveAggressionLimit547210 ||
		!update.StatusFlags.Has(object.MonStatusCanCastSpells) ||
		update.StatusFlags.Has(object.MonStatusBot) ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 {
		return false
	}
	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) {
		if update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0 {
			return false
		}
	} else if update.StatusFlags.Has(object.MonStatusCanBlock) {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Cur < health.Baseline {
		return false
	}
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	return !s.monsterMainInversionCanAct547210(unit, update)
}

// monsterMainInversionCanAct547210 implements the guards and missile query at
// GAME.EXE 005408D0. A matching missile is enough to reject the no-op path;
// the regular update selects a spell and schedules the cast.
func (s *Server) monsterMainInversionCanAct547210(unit *Object, update *MonsterUpdateData) bool {
	if !unit.ObjFlags.Has(object.FlagEnabled) ||
		!update.StatusFlags.Has(object.MonStatusCanCastSpells) ||
		unit.HasEnchant(ENCHANT_ANTI_MAGIC) ||
		s.Frame() < update.InversionReadyFrame {
		return false
	}
	if action := update.AIStackHead().Type(); action >= ai.ACTION_CAST_SPELL_ON_OBJECT && action <= ai.ACTION_CAST_DURATION_SPELL {
		return false
	}
	// A missing balance table is only possible in isolated unit tests. Treat
	// it as actionable so production code never proves a no-op with an
	// unknown InversionRange.
	if s.Balance.file == nil {
		return true
	}
	radius := monsterInversionSearchRadius_540945(s.Balance.Float("InversionRange"))
	return s.monsterMainInversionThreat547210(unit, radius)
}

func (s *Server) monsterMainInversionThreat547210(unit *Object, radius float32) bool {
	found := false
	s.Map.EachMissileInCircle(unit.WorldPosition, radius, func(missile *Object) bool {
		if missile.UpdateData != nil && missile.ObjSubClass.AsMissile().Has(object.MissileMagic) &&
			missile.UpdateDataMissile().Target == unit {
			found = true
			return false
		}
		return true
	})
	return found
}

func (s *Server) monsterMainHasNearbyMissile547210(unit *Object, radius float32) bool {
	found := false
	s.Map.EachMissileInCircle(unit.WorldPosition, radius, func(*Object) bool {
		found = true
		return false
	})
	return found
}

// monsterMainScriptedFaceNoop547210 covers passive monsters temporarily facing
// a script location or object outside the dialog-owned state above. Low
// aggression rules out target acquisition, combat casting, and food search;
// the remaining gates explicitly exclude shield blocking, definition-driven
// dodging, mimic behavior, and an eligible low-health retreat.
func (s *Server) monsterMainScriptedFaceNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) {
		return false
	}
	head := update.AIStackHead().Type()
	if head != ai.ACTION_FACE_LOCATION && head != ai.ACTION_FACE_OBJECT ||
		unit.Buffs != 0 || update.CurrentEnemy != nil ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression >= monsterMainPassiveAggressionLimit547210 ||
		update.StatusFlags.HasAny(object.MonStatusCanCastSpells|object.MonStatusBot) ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 {
		return false
	}
	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) {
		if update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0 {
			return false
		}
	} else if update.StatusFlags.Has(object.MonStatusCanBlock) {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Cur < health.Baseline {
		return false
	}
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	return true
}

// monsterMainAmbientIdleNoop547210 covers the IDLE interval between ROAM and
// WAIT for War01A's medium-low-aggression ambient creatures. GAME.EXE does
// not acquire an enemy below the 0.33000001 aggression boundary. A retained
// enemy is only actionable after the three-second move-attempt cooldown and
// inside FleeRange. The cadence-driven food scan is completed by the caller
// after this function proves that no earlier branch is active.
func (s *Server) monsterMainAmbientIdleNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 || update.AIStack[0].Type() != ai.ACTION_IDLE ||
		unit.Buffs != 0 || update.StatusFlags != 0 ||
		update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression <= monsterMainPassiveAggressionLimit547210 || update.Aggression >= 0.33000001 {
		return false
	}
	health := unit.HealthData
	if health == nil {
		return false
	}
	moveCooldown := s.Frame()-update.MoveAttemptFrame < 3*s.TickRate()
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 && !moveCooldown &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	if enemy := update.CurrentEnemy; enemy != nil && unit.BaseMovementSpeed >= 0.0099999998 && !moveCooldown {
		delta := enemy.WorldPosition.Sub(unit.WorldPosition)
		if float64(delta.X*delta.X+delta.Y*delta.Y) < float64(update.FleeRange)*float64(update.FleeRange) {
			return false
		}
	}
	return true
}

// monsterMainLowAggressionRandomWalkNoop547210 covers the initial state used
// by roaming ambient creatures such as a freshly created Rat. GAME.EXE does
// not perform its periodic enemy acquisition below aggression 0.33000001;
// sight selection has already happened before this function. With no combat
// capabilities or buffs, the remaining main-AI transitions are retreat, the
// low-aggression flee path, and the final cadence-driven food scan.
// RANDOM_WALK itself is updated by the action dispatcher after main AI returns.
func (s *Server) monsterMainLowAggressionRandomWalkNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 || update.AIStack[0].Type() != ai.ACTION_RANDOM_WALK ||
		unit.Buffs != 0 || update.StatusFlags != 0 ||
		update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		!unit.ObjFlags.Has(object.FlagEnabled) || unit.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression <= monsterMainPassiveAggressionLimit547210 || update.Aggression >= 0.33000001 ||
		unit.BaseMovementSpeed < 0.0099999998 || update.FleeRange < 0 {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Max == 0 {
		return false
	}
	if s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	if enemy := update.CurrentEnemy; enemy != nil {
		delta := enemy.WorldPosition.Sub(unit.WorldPosition)
		if float64(delta.X*delta.X+delta.Y*delta.Y) < float64(update.FleeRange)*float64(update.FleeRange) {
			return false
		}
	}
	return true
}

// monsterMainDialogNoop547210 keeps a passive NPC's scripted face-target
// action running while the host player is already in that NPC's dialog. The
// main AI has no independent state change left in this exact dialog state;
// the action dispatcher below it still turns the NPC toward the player.
func (s *Server) monsterMainDialogNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if !noxflags.HasGame(noxflags.GameModeCoop) || update.AIStackIndex < 0 ||
		int(update.AIStackIndex) >= len(update.AIStack) ||
		update.AIStackHead().Type() != ai.ACTION_FACE_OBJECT ||
		unit.XStatusFlags&0x10 == 0 || unit.Buffs != 0 || update.CurrentEnemy != nil ||
		update.StatusFlags&^object.MonStatusCanSeeFriends != 0 ||
		update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		unit.InvFirstItem != nil || update.MonsterDef == nil ||
		update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		update.Aggression >= monsterMainPassiveAggressionLimit547210 {
		return false
	}
	host := s.Players.HostUnit()
	if host == nil || host.UpdateData == nil || !host.ObjClass.Has(object.ClassPlayer) ||
		host.UpdateDataPlayer().DialogWith != unit {
		return false
	}
	health := unit.HealthData
	return health != nil && health.Cur >= health.Baseline &&
		(health.Max == 0 || unit.BaseMovementSpeed < 0.0099999998 ||
			float64(health.Cur)/float64(health.Max) > float64(update.RetreatLevel))
}

// monsterMainWaitNoop547210 covers the short WAIT inserted by ambient ROAM.
// This exact passive state cannot acquire an enemy, cast, retreat, block,
// dodge, or change its stack before the final periodic food check.
func (s *Server) monsterMainWaitNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 || update.AIStack[0].Type() != ai.ACTION_WAIT ||
		unit.Buffs != 0 ||
		update.StatusFlags != 0 || update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		unit.InvFirstItem != nil || update.MonsterDef == nil ||
		update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		!s.monsterMainConversationImpossible547210(unit, update) {
		return false
	}
	health := unit.HealthData
	if health == nil {
		return false
	}
	// The retreat branch is suppressed for three seconds after the last move
	// attempt. This is the state used by newly loaded War01A NPCs whose current
	// health has not yet been raised from zero to Max.
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	if enemy := update.CurrentEnemy; enemy != nil {
		delta := enemy.WorldPosition.Sub(unit.WorldPosition)
		if float64(delta.X*delta.X+delta.Y*delta.Y) < float64(update.FleeRange)*float64(update.FleeRange) {
			return false
		}
	}
	return true
}

// monsterMainRoamTracking547210 covers the medium-low-aggression ROAM path
// used by War01A's ambient fish. With every combat, spell, retreat, hunger,
// block, dodge, conversation, and mimic predicate ruled out, the only work
// left in GAME.EXE 00547210 is its movement-progress bookkeeping. The
// frustration branch remains unhandled because it can push randomized AI
// actions.
func (s *Server) monsterMainRoamTracking547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 || update.AIStack[0].Type() != ai.ACTION_ROAM ||
		unit.Buffs != 0 || update.StatusFlags != 0 ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 ||
		unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) ||
		!unit.ObjFlags.Has(object.FlagEnabled) || unit.ObjFlags.Has(object.FlagDestroyed) ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.Aggression < 0.079999998 || update.Aggression > 0.33000001 ||
		unit.BaseMovementSpeed < 0.0099999998 {
		return false
	}
	health := unit.HealthData
	if health == nil ||
		health.Max != 0 && float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	// A current enemy only changes this low-aggression path when it is within
	// FleeRange (and the move-attempt cooldown has expired). Reject the whole
	// distance range conservatively so the native path never hides a flee
	// transition; farther enemies leave the bookkeeping path unchanged.
	if enemy := update.CurrentEnemy; enemy != nil {
		delta := enemy.WorldPosition.Sub(unit.WorldPosition)
		if float64(delta.X*delta.X+delta.Y*delta.Y) < float64(update.FleeRange)*float64(update.FleeRange) {
			return false
		}
	}
	dx := float64(math.Float32frombits(update.MoveProgressXBits)) - float64(unit.WorldPosition.X)
	dy := float64(math.Float32frombits(update.MoveProgressYBits)) - float64(unit.WorldPosition.Y)
	if dx*dx+dy*dy > 225.0 {
		update.MoveProgressFrame = s.Frame()
		update.MoveProgressXBits = math.Float32bits(unit.WorldPosition.X)
		update.MoveProgressYBits = math.Float32bits(unit.WorldPosition.Y)
		return true
	}
	return s.Frame()-update.MoveProgressFrame <= s.TickRate()/2
}

// monsterMainQuiescentNoop547210 covers an IDLE/GUARD monster for which all
// state-changing predicates in 00547210 are false. The missile check is
// deliberately conservative: any nearby missile leaves the unit to the
// remaining implementation, even when the original geometry test would have
// rejected that missile.
func (s *Server) monsterMainQuiescentNoop547210(unit *Object, update *MonsterUpdateData) bool {
	if update.AIStackIndex != 0 ||
		(update.AIStack[0].Type() != ai.ACTION_IDLE && update.AIStack[0].Type() != ai.ACTION_GUARD) ||
		unit.Buffs != 0 || update.CurrentEnemy != nil ||
		!s.monsterMainConversationImpossible547210(unit, update) ||
		update.StatusFlags.HasAny(object.MonStatusCanCastSpells|object.MonStatusBot) ||
		update.MonsterDef == nil {
		return false
	}
	health := unit.HealthData
	if health == nil {
		return false
	}
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	return !s.monsterMainHasNearbyMissile547210(unit, 100)
}

func (s *Server) monsterMainConversationImpossible547210(unit *Object, update *MonsterUpdateData) bool {
	if !noxflags.HasGame(noxflags.GameModeCoop) || unit.XStatusFlags&0x10 == 0 {
		return true
	}
	host := s.Players.HostUnit()
	if host == nil || host.ObjFlags.Has(object.FlagNoUpdate) || update.HasAction(ai.ACTION_WAIT_RELATIVE) {
		return true
	}
	if !host.ObjClass.Has(object.ClassPlayer) || host.UpdateData == nil {
		return false
	}
	player := host.UpdateDataPlayer().Player
	if player == nil {
		return false
	}
	return !monsterCursorWithinConversationRadius_5472F9(player.CursorVec, unit.WorldPosition)
}

// monsterMainPassiveNoop547210 recognizes the low-aggression IDLE/GUARD state
// used by War01A's Jennifer and Horrendous. These checks deliberately describe
// branch predicates, not monster types: expanding the set without proving
// every remaining 00547210 branch would hide an unported AI transition.
func (s *Server) monsterMainPassiveNoop547210(unit *Object, update *MonsterUpdateData) bool {
	return s.monsterMainPassiveNoopCore547210(unit, update, false, false, false)
}

// monsterMainPassiveAfterConversation547210 admits the same passive branch
// after the live co-op cursor predicate at 00547287..005473E9 has already
// been evaluated. Conversation-capable monsters require both cursor hooks;
// without them the native path cannot prove that the original transition was
// skipped. This also covers the WAIT above NO_VISIBLE_ENEMY and
// NO_INTERESTING_SOUND dependencies installed by 005466F0: below aggression
// 0.08, GAME.EXE skips its enemy, flee, dodge, edible, and movement-progress
// branches, so that stack is unchanged by 00547210.
func (s *Server) monsterMainPassiveAfterConversation547210(unit *Object, update *MonsterUpdateData, runtime MonsterMainRuntime547210) bool {
	if noxflags.HasGame(noxflags.GameModeCoop) && unit.XStatusFlags&0x10 != 0 &&
		(runtime.GUICursorActive == nil || runtime.FindObjectAtCursor == nil) {
		return false
	}
	return s.monsterMainPassiveNoopCore547210(unit, update, true, true, true)
}

func (s *Server) monsterMainPassiveNoopCore547210(unit *Object, update *MonsterUpdateData, conversationChecked, allowFaceAction, allowWaitAction bool) bool {
	if update.AIStackIndex < 0 || int(update.AIStackIndex) >= len(update.AIStack) {
		return false
	}
	head := update.AIStackHead().Type()
	if head != ai.ACTION_IDLE && head != ai.ACTION_GUARD &&
		(!allowWaitAction || head != ai.ACTION_WAIT) &&
		(!allowFaceAction || head != ai.ACTION_FACE_LOCATION && head != ai.ACTION_FACE_OBJECT &&
			head != ai.ACTION_FACE_ANGLE && head != ai.ACTION_SET_ANGLE) {
		return false
	}
	if unit.Buffs != 0 ||
		(update.MonsterDef != nil && update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0) ||
		!(update.Aggression < monsterMainPassiveAggressionLimit547210) {
		return false
	}
	// CurrentEnemy is only inspected by the movement/flee block guarded by
	// !sub_534440, and inventory is only searched by the final edible block
	// behind the same guard. Both are therefore inert below aggression 0.08.
	// In co-op, xstatus 0x10 can open the under-cursor conversation stack.
	if !conversationChecked && noxflags.HasGame(noxflags.GameModeCoop) && unit.XStatusFlags&0x10 != 0 {
		return false
	}
	// Spell inversion, missile blocking, and mimic morphing are independent of
	// aggression and therefore must be ruled out explicitly.
	if update.StatusFlags.HasAny(object.MonStatusCanCastSpells | object.MonStatusCanBlock | object.MonStatusBot) {
		return false
	}
	// NPC weapon and armor flags can enter either shield-block branch even when
	// StatusFlags itself has no blocking capability.
	if uint8(unit.ObjSubClass)&0x10 != 0 &&
		(update.WeaponEquipFlags&0x400 != 0 || update.ArmorEquipFlags&0x3000000 != 0) {
		return false
	}
	// The retreat branch is skipped for Max==0, stationary monsters, or health
	// strictly above the configured threshold. Use float64 to match the x87
	// comparison of the two uint16 health values against the stored float32.
	health := unit.HealthData
	if health == nil {
		return false
	}
	if health.Max != 0 && unit.BaseMovementSpeed >= 0.0099999998 &&
		s.Frame()-update.MoveAttemptFrame >= 3*s.TickRate() &&
		!update.HasAction(ai.ACTION_FLEE) && !update.HasAction(ai.ACTION_RETREAT) &&
		!update.HasAction(ai.ACTION_RETREAT_TO_MASTER) &&
		float64(health.Cur)/float64(health.Max) <= float64(update.RetreatLevel) {
		return false
	}
	return true
}

// MonsterMainPassiveShopkeeper547210 handles the exact no-op path used by a
// passive shopkeeper in a regular game. The original function reaches no
// state-changing branch when the shopkeeper is idle or guarding, healthy,
// unbuffed, unarmed, has no target, and has no monster status capabilities
// enabled.
//
// It returns false for every other state so that callers cannot accidentally
// treat this narrow, verified path as the complete 00547210 implementation.
func (s *Server) MonsterMainPassiveShopkeeper547210(unit *Object) bool {
	if unit == nil || unit.UpdateData == nil ||
		!unit.ObjClass.Has(object.ClassMonster) ||
		!unit.ObjSubClass.AsMonster().Has(object.MonsterShopkeeper) ||
		noxflags.HasGame(noxflags.GameModeQuest) ||
		(noxflags.HasGame(noxflags.GameModeCoop) && unit.XStatusFlags&0x10 != 0) ||
		unit.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		unit.Buffs != 0 || unit.InvFirstItem != nil {
		return false
	}
	update := unit.UpdateDataMonster()
	if update.AIStackIndex != 0 ||
		(update.AIStack[0].Type() != ai.ACTION_IDLE && update.AIStack[0].Type() != ai.ACTION_GUARD) ||
		update.CurrentEnemy != nil || update.StatusFlags != 0 ||
		update.WeaponEquipFlags != 0 || update.ArmorEquipFlags != 0 ||
		update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&8 != 0 {
		return false
	}
	health := unit.HealthData
	if health == nil || health.Cur < health.Baseline || health.Max != 0 && health.Cur < health.Max {
		return false
	}
	return true
}
