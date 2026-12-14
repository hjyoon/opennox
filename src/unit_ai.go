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
	s                      *Server
	soundEventPool         alloc.ClassT[MonsterSoundEvent] // GAME.EXE 0081AEA0. Created at 0050CD70.
	soundEventHead         *MonsterSoundEvent              // GAME.EXE 0081AEA4. Most recently queued sound.
	soundFadeCutoffPercent int                             // GAME.EXE 0075ABF0. 00501ADA stores the clamped cutoff.
	lastHeardSoundPosition types.Pointf                    // GAME.EXE 0081AEA8/0081AEAC. Debug marker.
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
		condition := &stack[conditionIndex]
		conditionType := condition.Type()
		if !conditionType.IsCondition() {
			inAlternativeGroup = false
			continue
		}
		switch conditionType {
		case ai.DEPENDENCY_OR: // 00546AE9. Start a group that accepts any member.
			inAlternativeGroup = true
			anyAlternativeSatisfied = false
			continue
		case ai.DEPENDENCY_UNINTERRUPTABLE: // 0054708C. Stop evaluating the stack.
			return
		}

		conditionSatisfied := controller.evaluateMonsterActionCondition_546A70(monster, update, condition, conditionType)
		if inAlternativeGroup {
			anyAlternativeSatisfied = anyAlternativeSatisfied || conditionSatisfied
			if conditionIndex > 0 && stack[conditionIndex-1].Type().IsCondition() {
				continue
			}
			// 00546FE3 accepts the group after visiting all of its members.
			conditionSatisfied = anyAlternativeSatisfied
		}
		if conditionSatisfied {
			continue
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

// evaluateMonsterActionCondition_546A70 evaluates one condition using the
// entry update and the live stack slot at the original dispatch points.
func (controller *aiData) evaluateMonsterActionCondition_546A70(monster *server.Object, update *server.MonsterUpdateData, condition *server.AIStackItem, conditionType ai.ActionType) bool {
	conditionSatisfied := true
	// VISIBLE_FRIEND, VISIBLE_FOOD, NO_VISIBLE_FRIEND, and unknown condition
	// IDs share the default pass path at 00546FBE.
	switch conditionType {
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
	case ai.DEPENDENCY_NOT_MOVED: // 00546FA2 (PE32 0x146FA2).
		current, previous := monster.Pos(), monster.PreviousPosition
		// 00546FAA/00546FB7 test x87 C3 alone, accepting unordered comparisons.
		conditionSatisfied = !(current.X < previous.X || current.X > previous.X) &&
			!(current.Y < previous.Y || current.Y > previous.Y)
	}
	return conditionSatisfied
}

const monsterSoundEventNativeSize = 24 + 4*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[monsterSoundEventNativeSize-unsafe.Sizeof(MonsterSoundEvent{})]

// MonsterSoundEvent corresponds to the 0x18-byte PE32 record initialized by GAME.EXE 0050CD40.
type MonsterSoundEvent struct {
	soundID    sound.ID           // PE32 +0x00. 0050CDA0 stores the sound definition ID.
	source     *server.Object     // PE32 +0x04. 0050CDA2 stores the emitting object.
	position   types.Pointf       // PE32 +0x08/+0x0C. 0050CDA7 and 0050CDAD store X/Y.
	eventFrame uint32             // PE32 +0x10. 0050CDB6 stores the submission frame.
	nextEvent  *MonsterSoundEvent // PE32 +0x14. 0050CDBF links the previous list head.
}

// Deprecated: use MonsterSoundEvent.
type MonsterListen = MonsterSoundEvent

// clearMonsterSoundEvents_50D1C0 empties the pending list corresponding to 0081AEA4.
func (controller *aiData) clearMonsterSoundEvents_50D1C0() {
	controller.soundEventPool.FreeAllObjects()
	controller.soundEventHead = nil
}

// freeMonsterSoundEvents_50D1E0 releases the pool and clears the head as in
// GAME.EXE 0050D1E0 (PE32 file offset 0x10D1E0).
func (controller *aiData) freeMonsterSoundEvents_50D1E0() {
	if controller.soundEventPool.Class != nil {
		controller.soundEventPool.Free()
	}
	controller.soundEventHead = nil
}

// enqueueMonsterSound_50CD40 prepends a sound after checking its hearing flags and owner.
// GAME.EXE 0050CD40 (PE32 file offset 0x10CD40) initializes the class before checking ownership.
func (controller *aiData) enqueueMonsterSound_50CD40(soundID sound.ID, source *server.Object, position types.Pointf) {
	if controller.s.Audio.HearingFlags_501900(soundID) == 0 {
		return
	}
	if controller.soundEventPool.Class == nil {
		controller.soundEventPool = alloc.NewClassT("MonsterListen", MonsterSoundEvent{}, 128)
	}
	if source.GetOwnerUnit() == nil {
		return
	}

	newEvent := controller.soundEventPool.NewObject()
	if newEvent == nil {
		return
	}
	*newEvent = MonsterSoundEvent{
		soundID:    soundID,
		source:     source,
		position:   position,
		eventFrame: controller.s.Frame(),
	}
	newEvent.nextEvent = controller.soundEventHead
	controller.soundEventHead = newEvent
}

// updateMonsterHearing_50CDD0 remembers the loudest eligible sound and removes
// expired entries from the shared list. GAME.EXE 0050CDD0 (PE32 file offset 0x10CDD0).
func (controller *aiData) updateMonsterHearing_50CDD0(listener *server.Object) {
	// 0050CDEF uses the same health gate as sight.
	if !legacy.ObjectIsAliveForAI_528190(listener) {
		return
	}

	// The fish, frog and rat checks run before any list entry is visited.
	if controller.s.IsFish(listener) || controller.s.IsFrog(listener) || controller.s.IsRat(listener) {
		return
	}

	var (
		previousEvent     *MonsterSoundEvent
		nextEvent         *MonsterSoundEvent
		loudestEvent      *MonsterSoundEvent
		loudestAudibility int
	)
	update := listener.UpdateDataMonster()
	for event := controller.soundEventHead; event != nil; event = nextEvent {
		nextEvent = event.nextEvent
		// At 0050CE4D, a future frame or an age above two frames expires the entry.
		if controller.s.Frame() < event.eventFrame || controller.s.Frame()-event.eventFrame > 2 {
			if previousEvent != nil {
				previousEvent.nextEvent = nextEvent
			} else {
				controller.soundEventHead = event.nextEvent
			}
			controller.soundEventPool.FreeObjectFirst(event)
		} else {
			if event.source != nil && event.source.Flags().Has(object.FlagDestroyed) {
				event.source = nil
			}
			if update.HeardSoundFrame <= event.eventFrame && controller.monsterCanHearSoundSource_50CF10(listener, event) {
				audibility := controller.monsterSoundAudibility_50D000(listener, event)
				// 0050CE95 accepts positive scores. 0050CE99 retains the first event on ties.
				if audibility > 0 && audibility > loudestAudibility {
					loudestAudibility = audibility
					loudestEvent = event
				}
			}
			previousEvent = event
		}
	}
	if loudestEvent != nil && shouldReplaceHeardSound_50CEE3(loudestEvent.eventFrame, update.HeardSoundFrame, loudestAudibility, update.HeardSoundScore) {
		controller.recordHeardMonsterSound_50D110(listener, loudestEvent, loudestAudibility)
	}
}

func shouldReplaceHeardSound_50CEE3(eventFrame, rememberedFrame uint32, audibility int, rememberedAudibility uint32) bool {
	// 0050CEE3 compares unsigned frames. 0050CEF5 compares signed PE32 scores.
	return eventFrame > rememberedFrame || int32(audibility) > int32(rememberedAudibility)
}

// monsterSoundAudibility_50D000 applies the hearing threshold before and after
// the wall trace. GAME.EXE 0050D000 (PE32 file offset 0x10D000) returns -1 when rejected.
func (controller *aiData) monsterSoundAudibility_50D000(listener *server.Object, event *MonsterSoundEvent) int {
	hearingFlags := controller.s.Audio.HearingFlags_501900(event.soundID)
	audibility := controller.soundAudibilityPercent_501AF0(event.soundID, event.position, listener.Pos())
	if !meetsSoundHearingThreshold_50D0C0(hearingFlags, audibility) {
		return -1
	}
	if !controller.s.MapTraceRayAt(listener.Pos(), event.position, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
		audibility = applySoundOcclusion_50D079(audibility)
	}
	if !meetsSoundHearingThreshold_50D0C0(hearingFlags, audibility) {
		return -1
	}
	return audibility
}

func setSoundFadeCutoff_501AC0(percentage int) {
	noxServer.ai.setSoundFadeCutoff_501AC0(percentage)
}

// GAME.EXE 00501AC0 (PE32 file offset 0x101AC0) clamps the cutoff stored at 0075ABF0.
func (controller *aiData) setSoundFadeCutoff_501AC0(percentage int) {
	percentage = clamp(percentage, 0, 100)
	controller.soundFadeCutoffPercent = percentage
}

// soundAudibilityPercent_501AF0 uses the distance limit loaded at 00501B03.
func (controller *aiData) soundAudibilityPercent_501AF0(soundID sound.ID, sourcePosition, listenerPosition types.Pointf) int {
	return soundAudibilityFromDistance_501AF0(controller.s.Audio.MaxDist(soundID), controller.soundFadeCutoffPercent, sourcePosition, listenerPosition)
}

// Keep the Win32 x87 53-bit arithmetic boundaries explicit and prevent a
// target compiler from contracting the square-plus-add sequence to FMA.
//
//go:noinline
func soundMul64Native501AF0(left, right float64) float64 { return left * right }

//go:noinline
func soundAdd64Native501AF0(left, right float64) float64 { return left + right }

//go:noinline
func soundSqrt64Native501AF0(value float64) float64 { return math.Sqrt(value) }

// soundAudibilityFromDistance_501AF0 models GAME.EXE 00501AF0 (PE32 file offset 0x101AF0).
func soundAudibilityFromDistance_501AF0(maxDistance, cutoffPercent int, sourcePosition, listenerPosition types.Pointf) int {
	maxDistance32 := int32(maxDistance)
	if maxDistance32 <= 0 {
		return 0
	}
	// Both FSUB results are spilled to m32real before the comparisons and
	// distance calculation. The original comparison tests C0 only, so an
	// unordered value follows the same path as a value below maxDistance.
	horizontalDelta := sourcePosition.X - listenerPosition.X
	verticalDelta := sourcePosition.Y - listenerPosition.Y
	if float64(horizontalDelta) >= float64(maxDistance32) || float64(verticalDelta) >= float64(maxDistance32) {
		return 0
	}
	// 00501B5D adds binary32 0.1 from 00583BB0. 00501B65 stores FSQRT as
	// binary64 before the integer conversion in 00419B10.
	distanceSquared := soundAdd64Native501AF0(
		soundAdd64Native501AF0(
			soundMul64Native501AF0(float64(verticalDelta), float64(verticalDelta)),
			soundMul64Native501AF0(float64(horizontalDelta), float64(horizontalDelta)),
		),
		float64(float32(0.1)),
	)
	distance := soundSqrt64Native501AF0(distanceSquared)
	roundedDistance := roundSoundDistanceToDword_419B10(distance)
	if roundedDistance >= maxDistance32 {
		return 0
	}
	// LEA/SHL and IDIV operate on signed PE32 dwords.
	percentage := int32(100) * (maxDistance32 - roundedDistance) / maxDistance32
	percentage = max(int32(0), min(int32(100), percentage))
	if percentage <= int32(cutoffPercent) {
		return 0
	}
	return int(percentage)
}

// roundSoundDistanceToDword_419B10 returns the low dword of the signed qword conversion.
func roundSoundDistanceToDword_419B10(value float64) int32 {
	value = math.RoundToEven(value)
	const int64Limit = 9223372036854775808.0
	if math.IsNaN(value) || value >= int64Limit || value < -int64Limit {
		// Invalid FISTP qword stores 0x8000000000000000. The caller reads
		// only its low dword, which is zero.
		return 0
	}
	return int32(int64(value))
}

func applySoundOcclusion_50D079(percentage int) int {
	// FILD dword, FMUL 0.5f, FSTP m32real, then 00419A70's FISTP dword.
	// The explicit binary32 spill is observable for large inputs.
	scaled := float32(float64(int32(percentage)) * float64(float32(0.5)))
	return int(polygonFloatToIntNative4217B0(scaled))
}

// meetsSoundHearingThreshold_50D0C0 checks the inclusive limit in GAME.EXE
// 0050D0C0 (PE32 file offset 0x10D0C0). The high flag takes precedence.
func meetsSoundHearingThreshold_50D0C0(hearingFlags, percentage int) bool {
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

// monsterCanHearSoundSource_50CF10 checks the listener deadline, source
// allegiance and audio zone in GAME.EXE 0050CF10 (PE32 file offset 0x10CF10).
func (controller *aiData) monsterCanHearSoundSource_50CF10(listener *server.Object, event *MonsterSoundEvent) bool {
	update := listener.UpdateDataMonster()
	sourceController := event.source.FindOwnerChainPlayer()
	hearingFlags := controller.s.Audio.HearingFlags_501900(event.soundID)
	if update.HeardSoundFrame > controller.s.Frame() {
		return false
	}
	if sourceController == nil {
		if hearingFlags == 0 {
			return false
		}
	} else {
		if controller.s.IsEnemyTo(listener, sourceController) {
			if hearingFlags == 0 {
				return false
			}
		} else if hearingFlags&sound.HearingFromFriendlySources == 0 {
			return false
		}
	}
	if soundZone := controller.s.audioEventZoneNative501C00(event.position, event.source); soundZone != 0 {
		// 0050CFA6 calls nox_float2int (00419A70) for each coordinate.
		// polygonAtPointNative4217B0 preserves its ties-to-even conversion.
		listenerPolygon := polygonAtPointNative4217B0(listener.Pos(), 0)
		if listenerPolygon != nil && byte(soundZone) != polygonAudioZoneNative501C00(listenerPolygon) {
			return false
		}
	}
	return true
}

// recordHeardMonsterSound_50D110 saves the selected event and invokes ScriptHearEnemy.
// GAME.EXE 0050D110 (PE32 file offset 0x10D110) stamps the current frame at 0050D133.
func (controller *aiData) recordHeardMonsterSound_50D110(listener *server.Object, event *MonsterSoundEvent, audibility int) {
	update := listener.UpdateDataMonster()
	update.HeardSoundID = uint32(event.soundID)
	update.HeardSoundFrame = controller.s.Frame()
	update.HeardSoundScore = uint32(audibility)
	if event.source != nil {
		update.HeardSourceNetCode = event.source.NetCode
	} else {
		update.HeardSourceNetCode = 0
	}
	update.HeardSoundX = event.position.X
	update.HeardSoundY = event.position.Y
	// 0050D190 updates the monster coordinates and the debug marker together.
	controller.lastHeardSoundPosition = event.position
	sourceController := event.source.FindOwnerChainPlayer()
	controller.s.noxScript.ScriptCallback(&update.ScriptHearEnemy, sourceController, listener, server.NoxEventMonsterHearEnemy)
}

// lastHeardMonsterSoundPosition_50CD30 reads the debug marker returned by
// GAME.EXE 0050CD30 (PE32 file offset 0x10CD30).
func (controller *aiData) lastHeardMonsterSoundPosition_50CD30() types.Pointf {
	return controller.lastHeardSoundPosition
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
// (PE32 file offset 0x10A5C0). Hearing updates at 0050A603 and sight at 0050A72F.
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
	world.ai.updateMonsterHearing_50CDD0(monster)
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
			if s.Frame()-ud.ActionResetFrame <= s.TickRate()/2 || u.WorldPosition == u.PreviousPosition {
				if !u.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
					legacy.Nox_xxx_mobHealSomeone_5411A0(u)
				}
			} else {
				u.MonsterPushAction(ai.ACTION_FACE_LOCATION, u.PreviousPosition)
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
