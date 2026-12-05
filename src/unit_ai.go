package opennox

import (
	"math"
	"time"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	server.RegisterAIAction(AIActionIdle{})
	server.RegisterAIAction(AIActionCastOnObj{})
	server.RegisterAIAction(AIActionCastOnPos{})
	server.RegisterAIAction(AIActionCastDuration{})
	server.RegisterAIAction(AIActionReport{})
}

type aiData struct {
	s                  *Server
	allocListen        alloc.ClassT[MonsterListen]
	listenHead         *MonsterListen
	soundMuteThreshold int
	lastHeard          types.Pointf
}

func (a *aiData) Init(s *Server) {
	a.s = s
}

func (obj *Object) MaybePrintAIStack(event string) {
	obj.SObj().MaybePrintAIStack(event)
}

// applyMonsterActionDependencies_546A70 removes actions whose conditions fail.
// GAME.EXE 00546A70 (PE32 file offset 0x146A70) starts at the signed stack head.
// The jump table at 00547094 (PE32 file offset 0x147094) covers condition IDs 40–71.
func (controller *aiData) applyMonsterActionDependencies_546A70(monster *server.Object) {
	update := monster.UpdateDataMonster()
	stack := update.GetAIStack()
	if len(stack) == 0 {
		return
	}
	inAlternativeGroup := false
	anyAlternativeSatisfied := false
	for conditionIndex := len(stack) - 1; conditionIndex >= 0; conditionIndex-- {
		conditionSatisfied := true
		condition := &stack[conditionIndex]
		conditionType := condition.Type()
		if !conditionType.IsCondition() {
			inAlternativeGroup = false
			continue
		}
		// VISIBLE_FRIEND, VISIBLE_FOOD, NO_VISIBLE_FRIEND, and unknown condition
		// IDs share the default pass path at 00546FBE.
		switch conditionType {
		case ai.DEPENDENCY_OR: // 00546AE9. Start a group that accepts any member.
			inAlternativeGroup = true
			anyAlternativeSatisfied = false
			continue
		case ai.DEPENDENCY_TIME: // 00546AFE. Unsigned expiry frame at PE32 +0x04.
			conditionSatisfied = condition.ArgU32(0) > controller.s.Frame()
		case ai.DEPENDENCY_ALIVE: // 00546BC1. Target pointer at PE32 +0x04.
			target := condition.ArgObj(0)
			conditionSatisfied = target != nil && target.Class().HasAny(object.MaskUnits)
			if conditionSatisfied {
				health := target.HealthData
				conditionSatisfied = health.Cur != 0 || health.Max == 0
			}
			if !conditionSatisfied {
				update.HeardSoundID = 0
				update.HeardSoundFrame = controller.s.Frame() + controller.s.SecToFrames(1)
			}
		case ai.DEPENDENCY_UNDER_ATTACK: // 00546D7C. Last qualifying hit frame at PE32 +0x04.
			if monster.MonsterIsInjured() {
				if monster.DamageSource != nil {
					attacker := monster.DamageSource.GetOwnerUnit()
					if attacker != nil && attacker.Class().HasAny(object.MaskUnits) {
						condition.Args[0] = uintptr(controller.s.Frame())
					}
				}
			}
			conditionSatisfied = controller.s.Frame()-condition.ArgU32(0) <= controller.s.SecToFrames(10)
		case ai.DEPENDENCY_NOT_UNDER_ATTACK: // 00546DD1. Inspect the live damage source.
			if !monster.MonsterIsInjured() {
				break
			}
			if monster.DamageSource == nil {
				break
			}
			attacker := monster.DamageSource.GetOwnerUnit()
			if attacker == nil {
				break
			}
			if attacker.Class().HasAny(object.MaskUnits) {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_CAN_SEE: // 00546C09. Target pointer at PE32 +0x04.
			target := condition.ArgObj(0)
			if target == nil || !controller.s.CanInteract(monster, target, 0) {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_CANNOT_SEE: // 00546C2D. Check directed sight to the target at PE32 +0x04.
			target := condition.ArgObj(0)
			if target == nil || controller.s.CanSeeDir(monster, target) {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE: // 00546C4F. Trace the path to the target at PE32 +0x04.
			target := condition.ArgObj(0)
			if target == nil {
				conditionSatisfied = false
				break
			}
			monsterPosition, targetPosition := monster.Pos(), target.Pos()
			conditionSatisfied = !controller.s.MapTraceObstacles(monster, monsterPosition, targetPosition)
		case ai.DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION: // 00546E0A. Saved X/Y at PE32 +0x04/+0x08 and target at +0x0C.
			conditionSatisfied = monsterDependencyObjectAtVisibleLocation_546E0A(monster, condition, controller.s.CanInteract, controller.s.MapTraceRay)
		case ai.DEPENDENCY_OBJECT_FARTHER_THAN: // 00546B13. Radius at PE32 +0x04 and target at +0x0C.
			conditionSatisfied = monsterDependencyObjectDistance_546B13(monster, condition, false)
		case ai.DEPENDENCY_OBJECT_CLOSER_THAN: // 00546B3B. Radius at PE32 +0x04 and target at +0x0C.
			conditionSatisfied = monsterDependencyObjectDistance_546B13(monster, condition, true)
		case ai.DEPENDENCY_LOCATION_FARTHER_THAN: // 00546B63. Radius at PE32 +0x04 and X/Y at +0x0C/+0x10.
			conditionSatisfied = monsterDependencyLocationDistance_546B63(monster, condition, false)
		case ai.DEPENDENCY_LOCATION_CLOSER_THAN: // 00546B92. Radius at PE32 +0x04 and X/Y at +0x0C/+0x10.
			conditionSatisfied = monsterDependencyLocationDistance_546B63(monster, condition, true)
		case ai.DEPENDENCY_VISIBLE_ENEMY: // 00546C91. Read the cached update's current enemy.
			conditionSatisfied = update.CurrentEnemy != nil
		case ai.DEPENDENCY_NO_VISIBLE_ENEMY: // 00546CA4. Read the cached update's current enemy.
			conditionSatisfied = update.CurrentEnemy == nil
		case ai.DEPENDENCY_NO_VISIBLE_FOOD: // 00546CB7. Use the game mode's edible search radius.
			foodSearchRadius := 250.0
			if noxflags.HasGame(noxflags.GameModeQuest) {
				foodSearchRadius = 640.0
			}
			conditionSatisfied = controller.s.MonsterSearchEdible544A00(monster, float32(foodSearchRadius)) == nil
		case ai.DEPENDENCY_NO_INTERESTING_SOUND: // 00546CEA. Accept when the sound is absent or at least three seconds old.
			if update.HeardSoundID != 0 && controller.s.Frame()-update.HeardSoundFrame < controller.s.SecToFrames(3) {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_NO_NEW_ENEMY: // 00546D1B. Previous target pointer at PE32 +0x04.
			conditionSatisfied = monsterDependencyHasNoCloserEnemy_546D1B(monster, update, condition)
		case ai.DEPENDENCY_UNINTERRUPTABLE: // 0054708C. Stop evaluating the stack.
			return
		case ai.DEPENDENCY_IS_ENCHANTED: // 00546E7A. Enchantment ID at PE32 +0x04.
			conditionSatisfied = monster.HasEnchant(server.EnchantID(condition.Args[0]))
		case ai.DEPENDENCY_ENEMY_CLOSER_THAN: // 00546E8E. Radius at PE32 +0x04.
			conditionSatisfied = monsterDependencyEnemyDistance_546E8E(monster, update, condition, true)
		case ai.DEPENDENCY_NOT_HEALTHY: // 00546EC4. Compare the health fraction with the recovery threshold.
			conditionSatisfied = monsterHealthBelowResumeLevel_546EC4(monster, update)
		case ai.DEPENDENCY_WAIT_FOR_STAMINA: // 00546F0B. Continue waiting below the equipped weapon's stamina requirement.
			if int32(update.Stamina) >= server.WeaponStaminaByType4F7E80(update.WeaponEquipFlags) {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_ENEMY_FARTHER_THAN: // 00546E99. Radius at PE32 +0x04.
			conditionSatisfied = monsterDependencyEnemyDistance_546E8E(monster, update, condition, false)
		case ai.DEPENDENCY_UNDER_CURSOR: // 00546F2F. Use the host player's server cursor target.
			if cursorOwner := controller.s.Players.HostUnit(); cursorOwner == nil || legacy.FindServerObjectAtCursor_54AF40(cursorOwner) != monster {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_NOT_CORNERED: // 00546F4C. Reject a recent movement retry.
			conditionSatisfied = !controller.s.MonsterMoveAttemptRecent534810(monster)
		case ai.DEPENDENCY_LOCATION_IS_SAFE: // 00546F5A. Search around the X/Y at PE32 +0x04/+0x08.
			// 00546F69 initializes the flag cleared by the danger callback at 00547120.
			locationSafe := true
			controller.s.Map.EachObjInCircle(condition.ArgPos(0), 50.0, func(nearbyObject *server.Object) bool {
				if controller.s.UnitIsDangerous547120(nearbyObject, monster) {
					locationSafe = false
				}
				return true
			})
			if !locationSafe {
				conditionSatisfied = false
			}
		case ai.DEPENDENCY_NOT_FRUSTRATED: // 00546F86. Consume frustration when it rejects the condition.
			if update.StatusFlags.Has(object.MonStatusFrustrated) {
				conditionSatisfied = false
				update.StatusFlags &^= object.MonStatusFrustrated
			}
		case ai.DEPENDENCY_NOT_MOVED: // 00546FA2. Compare the current and previous coordinates.
			// Go equality treats a NaN coordinate as unequal. The original tests x87 C3.
			conditionSatisfied = monster.Pos() == monster.PrevPos
		}
		if !inAlternativeGroup {
			if conditionSatisfied {
				continue
			}
		} else {
			if conditionSatisfied {
				anyAlternativeSatisfied = true
			}
			if conditionIndex > 0 {
				if stack[conditionIndex-1].Type().IsCondition() {
					continue
				}
			}
			// Evaluate every member before accepting the group at 00546FE3.
			if anyAlternativeSatisfied {
				continue
			}
		}
		if noxflags.HasEngine(noxflags.EngineShowAI) {
			ai.Log.Printf("%d: %s DEPENDENCY '%s'@%d failed, popping:\n", controller.s.Frame(), monster.String(), conditionType.String(), conditionIndex)
		}
		// 0054703E removes the guarded action before 0054706A resets movement.
		for {
			monster.MonsterPopAction()
			if int(update.AIStackIndex) < conditionIndex || monster.AIStackEmptyAndIdle() {
				break
			}
		}
		stack = update.GetAIStack()
		conditionIndex = len(stack) - 1
		monster.MonsterActionReset()
		monster.MaybePrintAIStack("procDep")
	}
}

const monsterListenNativeSize = 24 + 4*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[monsterListenNativeSize-unsafe.Sizeof(MonsterListen{})]

type MonsterListen struct {
	snd   sound.ID       // 0, 0
	obj   *server.Object // 1, 4
	pos   types.Pointf   // 2, 8
	frame uint32         // 4, 16
	next  *MonsterListen // 5, 20
}

func (a *aiData) Reset() {
	a.allocListen.FreeAllObjects()
	//allocMonsterListen.Class = nil
	a.listenHead = nil
}

func (a *aiData) Free() {
	if a.allocListen.Class != nil {
		a.allocListen.Free()
	}
	a.listenHead = nil
}

func (a *aiData) NewSound(snd sound.ID, obj *server.Object, pos types.Pointf) {
	if a.s.Audio.HearingFlags_501900(snd) == 0 {
		return
	}
	if a.allocListen.Class == nil {
		a.allocListen = alloc.NewClassT("MonsterListen", MonsterListen{}, 128)
	}
	if obj.GetOwnerUnit() == nil {
		return
	}

	p := a.allocListen.NewObject()
	if p == nil {
		return
	}
	*p = MonsterListen{
		snd:   snd,
		obj:   obj,
		pos:   pos,
		frame: a.s.Frame(),
	}
	p.next = a.listenHead
	a.listenHead = p
}

func (a *aiData) listenToSounds_50CDD0(listener *server.Object) {
	// Not sure about this check. If unit is invulnerable, don't listen for anything?
	// Is present in vanilla though, so this might be some kind of weird fix for strange behaviour
	if legacy.Nox_xxx_checkIsKillable_528190(listener) == 0 {
		return
	}

	// Do not listen to anything if you are a fish, frog or rat
	if a.s.IsFish(listener) || a.s.IsFrog(listener) || a.s.IsRat(listener) {
		return
	}

	var (
		previous     *MonsterListen
		next         *MonsterListen
		loudestSound *MonsterListen
		loudestScore int
	)
	ud := listener.UpdateDataMonster()
	for event := a.listenHead; event != nil; event = next {
		next = event.next
		if a.s.Frame() < event.frame || a.s.Frame()-event.frame > 2 {
			if previous != nil {
				previous.next = next
			} else {
				a.listenHead = event.next
			}
			a.allocListen.FreeObjectFirst(event)
		} else {
			if event.obj != nil && event.obj.Flags().Has(object.FlagDestroyed) {
				event.obj = nil
			}
			if ud.HeardSoundFrame <= event.frame && a.monsterCanHearSound_50CF10(listener, event) {
				score := a.scoreMonsterSound_50D000(listener, event)
				// Retain the loudest positive score, as in 0050CEB6.
				if score > 0 && score > loudestScore {
					loudestScore = score
					loudestSound = event
				}
			}
			previous = event
		}
	}
	if loudestSound != nil && monsterListenShouldEmitNative50CDD0(loudestSound.frame, ud.HeardSoundFrame, loudestScore, ud.HeardSoundScore) {
		a.emitHeardSound_50D110(listener, loudestSound, loudestScore)
	}
}

func monsterListenShouldEmitNative50CDD0(eventFrame, previousFrame uint32, score int, previousScore uint32) bool {
	// GAME.EXE compares the frames as unsigned dwords, but the two sound
	// scores with a signed JLE. Keeping that distinction matters on 64-bit
	// hosts when a stale PE32 score has its high bit set.
	return eventFrame > previousFrame || int32(score) > int32(previousScore)
}

func (a *aiData) scoreMonsterSound_50D000(listener *server.Object, event *MonsterListen) int {
	hearingFlags := a.s.Audio.HearingFlags_501900(event.snd)
	score := a.soundFadePerc(event.snd, event.pos, listener.Pos())
	if !a.checkSoundThreshold(hearingFlags, score) {
		return -1
	}
	if !a.s.MapTraceRayAt(listener.Pos(), event.pos, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
		score = soundOccludedPercentNative50D000(score)
	}
	if !a.checkSoundThreshold(hearingFlags, score) {
		return -1
	}
	return score
}

func nox_xxx_gameSetAudioFadeoutMb_501AC0(v int) {
	noxServer.ai.nox_xxx_gameSetAudioFadeoutMb(v)
}

func (a *aiData) nox_xxx_gameSetAudioFadeoutMb(v int) {
	v = clamp(v, 0, 100)
	a.soundMuteThreshold = v
}

func (a *aiData) soundFadePerc(snd sound.ID, p1, p2 types.Pointf) int {
	return soundFadePercentNative501AF0(a.s.Audio.MaxDist(snd), a.soundMuteThreshold, p1, p2)
}

// Keep the Win32 x87 53-bit arithmetic boundaries explicit and prevent a
// target compiler from contracting the square-plus-add sequence to FMA.
//
//go:noinline
func soundMul64Native501AF0(a, b float64) float64 { return a * b }

//go:noinline
func soundAdd64Native501AF0(a, b float64) float64 { return a + b }

//go:noinline
func soundSqrt64Native501AF0(value float64) float64 { return math.Sqrt(value) }

func soundFadePercentNative501AF0(maxDistance, muteThreshold int, p1, p2 types.Pointf) int {
	maxDistance32 := int32(maxDistance)
	if maxDistance32 <= 0 {
		return 0
	}
	// Both FSUB results are spilled to m32real before the comparisons and
	// distance calculation. The original comparison tests C0 only, so an
	// unordered value follows the same path as a value below maxDistance.
	dx := p1.X - p2.X
	dy := p1.Y - p2.Y
	if float64(dx) >= float64(maxDistance32) || float64(dy) >= float64(maxDistance32) {
		return 0
	}
	// 0x583BB0 is the binary32 value 0x3DCCCCCD. FSQRT is stored as a
	// binary64 and helper 00419B10 rounds it to a signed qword using the
	// default x87 round-to-nearest-even mode; this routine consumes EAX.
	distanceSquared := soundAdd64Native501AF0(
		soundAdd64Native501AF0(
			soundMul64Native501AF0(float64(dy), float64(dy)),
			soundMul64Native501AF0(float64(dx), float64(dx)),
		),
		float64(float32(0.1)),
	)
	distance := soundSqrt64Native501AF0(distanceSquared)
	dist := x87RoundQwordLowNative501AF0(distance)
	if dist >= maxDistance32 {
		return 0
	}
	// LEA/SHL and IDIV operate on signed PE32 dwords.
	v := int32(100) * (maxDistance32 - dist) / maxDistance32
	v = max(int32(0), min(int32(100), v))
	if v <= int32(muteThreshold) {
		return 0
	}
	return int(v)
}

func x87RoundQwordLowNative501AF0(value float64) int32 {
	value = math.RoundToEven(value)
	const int64Limit = 9223372036854775808.0
	if math.IsNaN(value) || value >= int64Limit || value < -int64Limit {
		// Invalid FISTP qword stores 0x8000000000000000. The caller reads
		// only its low dword, which is zero.
		return 0
	}
	return int32(int64(value))
}

func soundOccludedPercentNative50D000(percentage int) int {
	// FILD dword, FMUL 0.5f, FSTP m32real, then 00419A70's FISTP dword.
	// The explicit binary32 spill is observable for large inputs.
	scaled := float32(float64(int32(percentage)) * float64(float32(0.5)))
	return int(polygonFloatToIntNative4217B0(scaled))
}

func (a *aiData) checkSoundThreshold(hearingFlags, percentage int) bool {
	return soundPassesThresholdNative50D0C0(hearingFlags, percentage)
}

func soundPassesThresholdNative50D0C0(hearingFlags, percentage int) bool {
	const (
		highAudibilityThreshold_5C0494    = 89
		defaultAudibilityThreshold_5C0498 = 50
		lowAudibilityThreshold_5C049C     = 20
	)
	threshold := defaultAudibilityThreshold_5C0498
	if hearingFlags&sound.HearingRequireHighAudibility != 0 {
		threshold = highAudibilityThreshold_5C0494
	} else if hearingFlags&sound.HearingAllowLowAudibility != 0 {
		threshold = lowAudibilityThreshold_5C049C
	}
	return percentage >= threshold
}

func (a *aiData) monsterCanHearSound_50CF10(listener *server.Object, event *MonsterListen) bool {
	ud := listener.UpdateDataMonster()
	sourcePlayer := event.obj.FindOwnerChainPlayer()
	hearingFlags := a.s.Audio.HearingFlags_501900(event.snd)
	if ud.HeardSoundFrame > a.s.Frame() {
		return false
	}
	if sourcePlayer == nil {
		if hearingFlags == 0 {
			return false
		}
	} else {
		if a.s.IsEnemyTo(listener, sourcePlayer) {
			if hearingFlags == 0 {
				return false
			}
		} else if hearingFlags&sound.HearingFromFriendlySources == 0 {
			return false
		}
	}
	if soundZone := a.s.audioEventZoneNative501C00(event.pos, event.obj); soundZone != 0 {
		// 0050CFA6 calls nox_float2int (00419A70) for each coordinate.
		// polygonAtPointNative4217B0 preserves its ties-to-even conversion.
		listenerPolygon := polygonAtPointNative4217B0(listener.Pos(), 0)
		if listenerPolygon != nil && byte(soundZone) != polygonAudioZoneNative501C00(listenerPolygon) {
			return false
		}
	}
	return true
}

func (a *aiData) emitHeardSound_50D110(listener *server.Object, event *MonsterListen, score int) {
	ud := listener.UpdateDataMonster()
	ud.HeardSoundID = uint32(event.snd)
	ud.HeardSoundFrame = a.s.Frame()
	ud.HeardSoundScore = uint32(score)
	if event.obj != nil {
		ud.HeardSourceNetCode = event.obj.NetCode
	} else {
		ud.HeardSourceNetCode = 0
	}
	ud.HeardSoundX = event.pos.X
	ud.HeardSoundY = event.pos.Y
	a.lastHeard = event.pos
	sourcePlayer := event.obj.FindOwnerChainPlayer()
	a.s.noxScript.ScriptCallback(&ud.ScriptHearEnemy, sourcePlayer, listener, server.NoxEventMonsterHearEnemy)
}

func (a *aiData) lastHeardEvent() types.Pointf {
	return a.lastHeard
}

func (obj *Object) MonsterPopAction() int { // nox_xxx_monsterPopAction_50A160
	return obj.SObj().MonsterPopAction()
}

func (obj *Object) MonsterPushActionImpl(act ai.ActionType, file string, line int) *server.AIStackItem { // nox_xxx_monsterPushAction_50A260_impl
	return obj.SObj().MonsterPushActionImpl(act, file, line)
}

func (obj *Object) MonsterActionReset() {
	obj.SObj().MonsterActionReset()
}

func monsterRegenerateHP(u *server.Object) {
	// TODO: see if player update can share this logic as well
	if u.HealthData == nil {
		return
	}
	if u.Flags().Has(object.FlagDead) {
		return
	}
	s := u.Server()
	if int(s.Frame()-u.DamageFrame) <= int(s.SecToFrames(1)) {
		return
	}
	h := u.HealthData
	if h.Max == 0 || h.Cur >= h.Max {
		return
	}
	ext := u.GetExt()
	// Classic regen - should heal to max in N min
	interval := 3 * time.Minute
	if ext != nil && ext.HealthRegenToMax > 0 {
		interval = ext.HealthRegenToMax
	}
	intervalFr := s.DurToFrames(interval)
	// Usually the health is low, so we need to heal only 1 HP per N frames.
	regen := 1
	eachFrame := uint32(intervalFr / int(h.Max))
	if eachFrame == 0 {
		// In other cases do the opposite - heal N HP each frame.
		eachFrame = 1
		regen = int(uint32(h.Max) / uint32(intervalFr))
		if regen == 0 {
			regen = 1
		}
	}
	if ext != nil && ext.HealthRegenPerFrame >= 0 {
		// Override per-frame health regen (including zero).
		// We allow setting float value here, which we cannot save in HealthData.
		// Instead, we keep float fraction separately and increase regen by 1 once fraction gets integer part.
		mod, rem := math.Modf(float64(ext.HealthRegenPerFrame))
		regen = int(mod)
		if rem != 0 {
			dhp, drem := math.Modf(float64(ext.HealthFraction) + rem)
			regen += int(dhp)
			ext.HealthFraction = float32(drem)
		}
		eachFrame = 1 // every frame
	}
	if regen != 0 && s.Frame()%eachFrame == 0 {
		legacy.AdjustUnitHP_4EE460(u, regen)
	}
}

// updateMonster_50A5C0 runs the monster tick in GAME.EXE 0050A5C0
// (PE32 file offset 0x10A5C0). Sight updates at 0050A72F before action selection.
func updateMonster_50A5C0(monster *server.Object) {
	world := asObjectS(monster).getServer()
	update := monster.UpdateDataMonster()

	if update.ElectricHitTicks != 0 {
		update.ElectricHitTicks--
	}

	if generator := update.SpawnGenerator; generator != nil && generator.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
		update.SpawnGenerator = nil
	}
	legacy.RefreshMonsterAction_50A910(monster)
	world.ai.listenToSounds_50CDD0(monster)
	if !monster.Flags().Has(object.FlagEnabled) {
		return
	}
	world.AI.StackChanged = false
	if update.MonsterDef == nil {
		return
	}
	if !monster.Flags().HasAny(object.FlagDead | object.FlagDestroyed) {
		if update.StatusFlags.Has(object.MonStatusInjured) {
			if soundSet := legacy.Nox_xxx_monsterGetSoundSet_424300(monster); soundSet != nil {
				// GAME.EXE 0050A64E reads the injured sound ID at sound set +0x40.
				world.Audio.EventObj(sound.ID(*(*uint32)(unsafe.Add(soundSet, 0x40))), monster, 0, 0)
			}
			world.noxScript.ScriptCallback(&update.ScriptIsHit, monster.DamageSource, monster, server.NoxEventMonsterIsHit)
			if noxflags.HasEngine(noxflags.EngineShowAI) {
				currentHealth, maximumHealth := monster.Health()
				ai.Log.Printf("%d: HP = %d/%d\n", world.Frame(), currentHealth, maximumHealth)
			}
		}
		if pendingHit := update.PendingHitFrame; pendingHit != 0 && int(world.Frame()-pendingHit) >= int(world.SecToFrames(1)) {
			legacy.Nox_xxx_monsterPlayHurtSound_532800(monster)
			update.PendingHitFrame = 0
		}
		legacy.PlayMonsterIdleSound_5469B0(monster)
	}

	monsterRegenerateHP(monster)
	legacy.UpdateMonsterSight_5281F0(monster)
	legacy.Nox_xxx_monsterMainAIFn_547210(monster)
	world.ai.applyMonsterActionDependencies_546A70(monster)
	legacy.Nox_xxx_updateNPCAnimData_50A850(monster)
	stackChangedBeforeStart := world.AI.StackChanged
	currentAction := ai.ACTION_IDLE
	for {
		actionHead := update.AIStackHead()
		actionType := actionHead.Type()
		currentAction = actionType
		if actionHead.Started != 0 {
			if !world.AI.StackChanged {
				world.AI.StackChanged = stackChangedBeforeStart
			}
			break
		}
		actionHead.Started = 1
		world.AI.StackChanged = false
		if action := server.GetAIAction(actionType); action != nil {
			action.Start(monster)
		}
		if !world.AI.StackChanged {
			world.AI.StackChanged = stackChangedBeforeStart
			break
		}
	}
	if action := server.GetAIAction(currentAction); action != nil {
		action.Update(monster)
	}
	if world.AI.StackChanged {
		monster.MaybePrintAIStack("stack changed")
	}
	update.StatusFlags &^= object.MonStatusInjured
	legacy.Nox_xxx_monsterPolygonEnter_421FF0(monster)

	if stamina := update.Stamina; stamina < 100 {
		update.Stamina = stamina + uint8(100/world.TickRate())
	}
	if world.IsMimic(monster) {
		legacy.Nox_xxx_monsterMimicCheckMorph_534950(monster)
	}
	if world.Frame()-monster.DamageFrame > world.SecToFrames(3) {
		update.StatusFlags &^= object.MonStatusOnFire
	}
}

type AIActionIdle struct{}

func (AIActionIdle) Type() ai.ActionType {
	return ai.ACTION_IDLE
}
func (AIActionIdle) Start(obj *server.Object) {
	u := asObjectS(obj)
	s := u.Server()
	ud := u.UpdateDataMonster()
	cur := ud.AIStackHead()
	cur.Args[0] = uintptr(s.Frame())
}
func (AIActionIdle) End(_ *server.Object)    {}
func (AIActionIdle) Cancel(_ *server.Object) {}

func (AIActionIdle) Update(u *server.Object) {
	s := asObjectS(u).getServer()
	ud := u.UpdateDataMonster()
	// GAME.EXE 00546873 sign-extends the map's delay and compares all 32
	// bits of the elapsed frame count.
	elapsed := s.Frame() - ud.AIStackHead().ArgU32(0)
	if int32(elapsed) == int32(int16(ud.IdleCallbackDelayFrames)) {
		s.noxScript.ScriptCallback(&ud.ScriptLookingForEnemy, nil, u, server.NoxEventMonsterIdle)
	}
	if u.Flags().Has(object.FlagEnabled) && (u.HasModerateAggression_5343C0() || u.Nox_xxx_monsterCanAttackAtWill_534390()) {
		if enemy := asObjectS(ud.CurrentEnemy); enemy != nil {
			u.MonsterPushAction(ai.ACTION_FIGHT, enemy.Pos(), s.Frame())
			return
		}
		if legacy.MonsterInvestigateSound_5466F0(u) != 0 {
			return
		}
	}
	if !u.Flags().Has(object.FlagEnabled) || u.HasLowAggression_534440() || u.ReactToRecentDamage_545E60() == 0 {
		if s.IsMimic(u) {
			if !u.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
				legacy.Nox_xxx_mobHealSomeone_5411A0(u)
			}
		} else {
			if u.MonsterLookAtDamager() {
				return
			}
			if s.Frame()-ud.ActionResetFrame <= s.TickRate()/2 || u.PosVec == u.PrevPos {
				if !u.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
					legacy.Nox_xxx_mobHealSomeone_5411A0(u)
				}
			} else {
				u.MonsterPushAction(ai.ACTION_FACE_LOCATION, u.PrevPos)
			}
		}
	}
}

type AIActionCastOnObj struct{}

func (AIActionCastOnObj) Type() ai.ActionType {
	return ai.ACTION_CAST_SPELL_ON_OBJECT
}
func (AIActionCastOnObj) Start(_ *server.Object)  {}
func (AIActionCastOnObj) End(_ *server.Object)    {}
func (AIActionCastOnObj) Cancel(_ *server.Object) {}

func (AIActionCastOnObj) Update(obj *server.Object) {
	u := asObjectS(obj)
	ud := u.UpdateDataMonster()
	if ud.AIStackHead().Args[2] == 0 {
		u.MonsterPopAction()
		return
	}
	legacy.Nox_xxx_mobActionCast_5413B0(u.SObj(), 0)
	if ud.AnimationFinished != 0 {
		u.MonsterPopAction()
	}
}

type AIActionCastOnPos struct{}

func (AIActionCastOnPos) Type() ai.ActionType {
	return ai.ACTION_CAST_SPELL_ON_LOCATION
}
func (AIActionCastOnPos) Start(_ *server.Object)  {}
func (AIActionCastOnPos) End(_ *server.Object)    {}
func (AIActionCastOnPos) Cancel(_ *server.Object) {}

func (AIActionCastOnPos) Update(obj *server.Object) {
	u := asObjectS(obj)
	ud := u.UpdateDataMonster()
	legacy.Nox_xxx_mobActionCast_5413B0(u.SObj(), 1)
	if ud.AnimationFinished != 0 {
		u.MonsterPopAction()
	}
}

type AIActionCastDuration struct{}

func (AIActionCastDuration) Type() ai.ActionType {
	return ai.ACTION_CAST_DURATION_SPELL
}

func (AIActionCastDuration) Start(_ *server.Object) {}

func (AIActionCastDuration) Update(obj *server.Object) {
	u := asObjectS(obj)
	ud := u.UpdateDataMonster()
	if ud.AIStackHead().Args[2] != 0 {
		legacy.Nox_xxx_mobActionCast_5413B0(u.SObj(), 0)
	} else {
		u.MonsterPopAction()
	}
}

func (AIActionCastDuration) End(obj *server.Object) {
	u := asObjectS(obj)
	s := u.getServer()
	ud := u.UpdateDataMonster()
	s.Spells.Dur.CancelFor(spell.ID(ud.AIStackHead().ArgU32(0)), u)
}

func (AIActionCastDuration) Cancel(obj *server.Object) {
	u := asObjectS(obj)
	s := u.getServer()
	ud := u.UpdateDataMonster()
	s.Spells.Dur.CancelFor(spell.ID(ud.AIStackHead().ArgU32(0)), u)
	u.MonsterPopAction()
}

type AIActionReport struct{}

func (AIActionReport) Type() ai.ActionType {
	return ai.ACTION_REPORT
}

func (AIActionReport) Start(_ *server.Object)  {}
func (AIActionReport) End(_ *server.Object)    {}
func (AIActionReport) Cancel(_ *server.Object) {}

func (AIActionReport) Update(obj *server.Object) {
	u := asObjectS(obj)
	s := u.getServer()
	ud := u.UpdateDataMonster()
	u.MonsterPopAction()
	s.noxScript.ScriptCallback(&ud.ScriptEndOfWaypoint, nil, u.SObj(), server.NoxEventMonsterDone)
}
