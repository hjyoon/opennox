package server

import (
	"github.com/opennox/libs/object"
	"unsafe"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func monsterAnimationIndex533790(update *MonsterUpdateData, mimic, plant, zombie bool) int {
	// Keep the older private helper's invalid-head containment. The raw
	// public entry retains the original signed native stack addressing.
	if update.AIStackIndex < -1 || int(update.AIStackIndex) >= len(update.AIStack) {
		update = &MonsterUpdateData{AIStackIndex: -1, StatusFlags: update.StatusFlags, CurrentEnemy: update.CurrentEnemy}
	}
	predicate := func(value bool) func(*Object) uint32 {
		return func(*Object) uint32 {
			if value {
				return 1
			}
			return 0
		}
	}
	return int(MonsterAnimationNative533790(&Object{UpdateData: unsafe.Pointer(update)}, MonsterAnimationNativeRuntime533790{
		Mimic: predicate(mimic), Plant: predicate(plant), Zombie: predicate(zombie),
	}))
}

func monsterUpdateNonNPCAnim50A850(update *MonsterUpdateData, animationIndex int) {
	if update.AnimationFinished != 0 || update.AnimationTable == nil || animationIndex < 0 || animationIndex >= len(update.AnimationTable) {
		return
	}
	monsterUpdateAnim50A850(update, &update.AnimationTable[animationIndex])
}

func monsterUpdateAnim50A850(update *MonsterUpdateData, animation *MonsterAnim) {
	update.AnimationFrameCount = animation.frameCount
	if animation.frameCount == 0 {
		update.AnimationFinished = 1
		return
	}
	update.AnimationFrameTicks++
	if int(update.AnimationFrameTicks) < int(animation.frameDelay)+1 {
		return
	}
	update.AnimationFrameTicks = 0
	update.AnimationFrame++
	if update.AnimationFrame < animation.frameCount {
		return
	}
	if animation.loopFlag != 0 {
		update.AnimationFrame = 0
		return
	}
	update.AnimationFrame = animation.frameCount - 1
	update.AnimationFinished = 1
}

func (s *Server) monsterNPCActionAnim533D00(update *MonsterUpdateData) MonsterAnim {
	// Keep the older private helper's empty/invalid-head containment. The
	// raw public parent keeps original signed native stack addressing.
	if update.AIStackHead() == nil {
		return MonsterAnim{}
	}
	var scratch MonsterAnim
	result := MonsterNPCAnimationNative533D00(&Object{ObjSubClass: object.SubClass(object.MonsterNPC), UpdateData: unsafe.Pointer(update)}, MonsterNPCAnimationNativeRuntime533D00{
		WeaponAnimation: PlayerWeaponAnimation,
		Frames: func(index int32) (int32, int32) {
			frames, duration := s.PlayerAnimFrames(int(index))
			return int32(frames), int32(duration)
		},
		Scratch: func() *MonsterAnim { return &scratch },
	})
	return *result
}

// MonsterUpdateNPCAnim50A850 updates both native monster sprites and
// player-shaped NPCs without passing native pointers through the PE32 layout.
func (s *Server) MonsterUpdateNPCAnim50A850(unit *Object) bool {
	if unit == nil || unit.UpdateData == nil || !unit.ObjClass.Has(object.ClassMonster) {
		return false
	}
	update := unit.UpdateDataMonster()
	if unit.ObjSubClass.AsMonster().Has(object.MonsterNPC) {
		switch update.AIStackHead().Type() {
		case ai.ACTION_MELEE_ATTACK, ai.ACTION_MISSILE_ATTACK:
			// 0050A87E clears +483 even when a previous animation was
			// complete. Weapon attack owns the +481 frame and finish.
			update.AnimationFinished = 0
			return true
		}
		if update.AnimationFinished != 0 {
			return true
		}
		anim := s.monsterNPCActionAnim533D00(update)
		monsterUpdateAnim50A850(update, &anim)
		return true
	}
	ind := int(s.MonsterAnimationIndex533790(unit))
	monsterUpdateNonNPCAnim50A850(update, ind)
	return true
}
