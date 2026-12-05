// Retain the earlier variadic-hook comparison harness verbatim.
// Production uses the independently compared native raw entry.
package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

type monsterInterestingSoundHooks5466F0 struct {
	frame         func() uint32
	tickRate      func() uint32
	tileAt        func(types.Pointf) int
	pathReachable func(*Object, *types.Pointf) bool
	trace         func(types.Pointf, types.Pointf) bool
	random        func(int, int) int
	push          func(ai.ActionType, ...any) *AIStackItem
}

func monsterInterestingSound5466F0(unit *Object, hooks monsterInterestingSoundHooks5466F0) int {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	update := unit.UpdateDataMonster()
	frame := hooks.frame()
	if update.HeardSoundID == 0 || frame-update.HeardSoundFrame >= 3*hooks.tickRate() {
		return 0
	}
	pos := types.Pointf{X: update.HeardSoundX, Y: update.HeardSoundY}
	if unit.ObjSubClass.AsMonster().Has(object.MonsterImmuneFire) || hooks.tileAt(pos) != 6 {
		if hooks.pathReachable(unit, &pos) {
			if hooks.trace(unit.WorldPosition, pos) {
				hooks.push(ai.DEPENDENCY_NO_INTERESTING_SOUND)
				hooks.push(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				hooks.push(ai.ACTION_WAIT, frame+uint32(hooks.random(int(hooks.tickRate()), 2*int(hooks.tickRate()))))
				hooks.push(ai.ACTION_FACE_LOCATION, pos)
			} else {
				hooks.push(ai.DEPENDENCY_NO_INTERESTING_SOUND)
				hooks.push(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
				hooks.push(ai.DEPENDENCY_NOT_FRUSTRATED)
				hooks.push(ai.DEPENDENCY_LOCATION_IS_SAFE, pos)
				hooks.push(ai.ACTION_MOVE_TO, pos, 0)
			}
		}
	}
	update.HeardSoundID = 0
	return 1
}
