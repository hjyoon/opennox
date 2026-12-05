package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

// MonsterInterestingSoundNative5466F0 investigates the stored sound in GAME.EXE
// 005466F0 (PE32 file offset 0x1466F0). Terrain services receive the position
// at PE32 +0x18C/+0x190 in the cached update record.
func (monster *Object) MonsterInterestingSoundNative5466F0(
	reactive MonsterReactiveRuntime545DA0,
	tileAt func(*types.Pointf) int,
	pathReachable func(*Object, *types.Pointf) bool,
	trace func(types.Pointf, types.Pointf) bool,
) int {
	cachedUpdate := (*MonsterUpdateData)(monster.UpdateData)
	if cachedUpdate.HeardSoundID == 0 {
		return 0
	}
	if reactive.Frame()-cachedUpdate.HeardSoundFrame >= 3*reactive.TickRate() {
		return 0
	}
	heardPosition := (*types.Pointf)(unsafe.Pointer(&cachedUpdate.HeardSoundX))
	if monster.ObjSubClass&(1<<10) != 0 || tileAt(heardPosition) != 6 {
		if pathReachable(monster, heardPosition) {
			if trace(monster.WorldPosition, *heardPosition) {
				// The direct-reaction path reloads the monster's current update and clocks.
				monster.MonsterRecentSound545DA0(reactive)
			} else {
				reactive.Push(monster, ai.DEPENDENCY_NO_INTERESTING_SOUND)
				reactive.Push(monster, ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				reactive.Push(monster, ai.DEPENDENCY_NOT_FRUSTRATED)
				if safeLocationCondition := reactive.Push(monster, ai.DEPENDENCY_LOCATION_IS_SAFE); safeLocationCondition != nil {
					safeLocationCondition.Args[0] = uintptr(math.Float32bits(cachedUpdate.HeardSoundX))
					safeLocationCondition.Args[1] = uintptr(math.Float32bits(cachedUpdate.HeardSoundY))
				}
				if moveAction := reactive.Push(monster, ai.ACTION_MOVE_TO); moveAction != nil {
					moveAction.Args[0] = uintptr(math.Float32bits(cachedUpdate.HeardSoundX))
					moveAction.Args[1] = uintptr(math.Float32bits(cachedUpdate.HeardSoundY))
					moveAction.Args[2] = 0
				}
			}
		}
	}
	// Consume the sound in the update cached at entry.
	cachedUpdate.HeardSoundID = 0
	return 1
}
