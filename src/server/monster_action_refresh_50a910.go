package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// Each bit identifies an object-valued action argument in the original
// 005BF3F4 action metadata table. An action parameter occupies two PE32 words,
// so parameter 0 maps to Args[0] and parameter 1 maps to Args[2].
var monsterActionObjectArgMask50A910 = [72]uint8{
	ai.ACTION_ESCORT:                         1 << 1,
	ai.ACTION_MOVE_TO:                        1 << 1,
	ai.ACTION_FAR_MOVE_TO:                    1 << 1,
	ai.ACTION_MISSILE_ATTACK:                 1 << 1,
	ai.ACTION_CAST_SPELL_ON_OBJECT:           1 << 1,
	ai.ACTION_CAST_DURATION_SPELL:            1 << 1,
	ai.ACTION_FLEE:                           1 << 1,
	ai.ACTION_FACE_OBJECT:                    1 << 0,
	ai.ACTION_MOVE_TO_HOME:                   1 << 1,
	ai.DEPENDENCY_ALIVE:                      1 << 0,
	ai.DEPENDENCY_CAN_SEE:                    1 << 0,
	ai.DEPENDENCY_CANNOT_SEE:                 1 << 0,
	ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE:       1 << 0,
	ai.DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION: 1 << 1,
	ai.DEPENDENCY_OBJECT_FARTHER_THAN:        1 << 1,
	ai.DEPENDENCY_OBJECT_CLOSER_THAN:         1 << 1,
	ai.DEPENDENCY_NO_NEW_ENEMY:               1 << 0,
}

func (item *AIStackItem) objectArgMask50A910() uint8 {
	if item.Action >= uint32(len(monsterActionObjectArgMask50A910)) {
		return 0
	}
	return monsterActionObjectArgMask50A910[item.Action]
}

func monsterActionArgObject50A910(item *AIStackItem, param int) *Object {
	return item.ArgObj(2 * param)
}

func monsterActionSetPos50A910(item *AIStackItem, target *Object) {
	item.Args[0] = uintptr(math.Float32bits(target.WorldPosition.X))
	item.Args[1] = uintptr(math.Float32bits(target.WorldPosition.Y))
}

// A monster that skips its update can carry a player target beyond the
// destroyed-object check in 0050A910. Clear those references at pool release.
func (s *serverObjects) clearReleasedPlayerActionTargets(target *Object) {
	address := uintptr(unsafe.Pointer(target))
	for _, head := range [2]*Object{s.List, s.Pending} {
		for monster := head; monster != nil; monster = monster.ObjNext {
			if !monster.Class().Has(object.ClassMonster) || monster.UpdateData == nil {
				continue
			}
			update := monster.UpdateDataMonster()
			if update.PreferredEnemy == target {
				update.PreferredEnemy = nil
			}
			for i := 0; i < len(update.AIStack) && i <= int(update.AIStackIndex); i++ {
				item := &update.AIStack[i]
				mask := item.objectArgMask50A910()
				for param := range 2 {
					if mask&(1<<param) != 0 && item.Args[2*param] == address {
						item.Args[2*param] = 0
					}
				}
			}
		}
	}
}

func monsterActionRefresh50A910(unit *Object, canInteract func(*Object, *Object, int) bool) int {
	update := unit.UpdateDataMonster()
	if target := update.PreferredEnemy; target != nil && target.ObjFlags.HasAny(object.FlagDestroyed|object.FlagDead) {
		update.PreferredEnemy = nil
	}
	if update.AIStackIndex < 0 {
		return int(update.AIStackIndex)
	}
	for i := int(update.AIStackIndex); i >= 0; i-- {
		item := &update.AIStack[i]
		mask := item.objectArgMask50A910()
		for param := range 2 {
			if mask&(1<<param) == 0 {
				continue
			}
			target := monsterActionArgObject50A910(item, param)
			if target != nil && target.ObjFlags.Has(object.FlagDestroyed) {
				item.Args[2*param] = 0
			}
		}

		switch ai.ActionType(item.Action) {
		case ai.ACTION_ESCORT:
			if target := monsterActionArgObject50A910(item, 1); target != nil {
				monsterActionSetPos50A910(item, target)
			}
		case ai.ACTION_MOVE_TO, ai.ACTION_FAR_MOVE_TO:
			if target := monsterActionArgObject50A910(item, 1); target != nil {
				if canInteract(unit, target, 0) || unit.UpdateDataMonster().HasAction(ai.ACTION_ESCORT) {
					// 0050AA1C checks the live unit stack, then 0050AA2D
					// reloads the target from the entry-cached slot.
					monsterActionSetPos50A910(item, monsterActionArgObject50A910(item, 1))
				} else {
					item.Args[2] = 0
				}
			}
		case ai.ACTION_FIGHT:
			if target := update.CurrentEnemy; target != nil {
				monsterActionSetPos50A910(item, target)
			}
		case ai.ACTION_MISSILE_ATTACK:
			if target := monsterActionArgObject50A910(item, 1); target != nil && canInteract(unit, target, 0) {
				// 0050A9E9 reloads the slot after visibility; there is
				// no additional nil gate at the coordinate read.
				monsterActionSetPos50A910(item, monsterActionArgObject50A910(item, 1))
			}
		}
	}
	return 0
}

// MonsterActionRefresh50A910 updates pointer-bearing action arguments without
// interpreting MonsterUpdateData or AIStackItem through PE32 byte offsets.
func (s *Server) MonsterActionRefresh50A910(unit *Object) int {
	if unit == nil || unit.UpdateData == nil {
		return -1
	}
	return monsterActionRefresh50A910(unit, s.CanInteract)
}
