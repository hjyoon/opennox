package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// MonsterPatrolRequest515680 is the request layout shared with the C entry.
type MonsterPatrolRequest515680 struct {
	Origin      types.Pointf // PE32 +0x00 and +0x04, copied to the guard action at 005156D0.
	FacingPoint types.Pointf // PE32 +0x08 and +0x0C, used in the direction delta at 005156A7.
	SightRange  float32      // PE32 +0x10, copied to the monster update at 005156EF.
}

// MonsterGoPatrolFromRecord515680 applies a guard request from the original ABI.
func MonsterGoPatrolFromRecord515680(unit *Object, request *MonsterPatrolRequest515680) {
	guardMonsterFromScriptRequest_515680(unit, request)
}

// guardMonsterFromScriptRequest_515680 computes the direction delta before
// clearing the stack. The origin and sight range are read after the action
// callbacks. GAME.EXE PE32 file offset 0x115680.
func guardMonsterFromScriptRequest_515680(unit *Object, request *MonsterPatrolRequest515680) bool {
	if unit == nil || request == nil || unit.UpdateData == nil ||
		!unit.ObjClass.Has(object.ClassMonster) || unit.ObjFlags.Has(object.FlagDead) {
		return false
	}
	update := unit.UpdateDataMonster()
	dx := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(request.FacingPoint.X), -float64(request.Origin.X)))
	dy := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(request.FacingPoint.Y), -float64(request.Origin.Y)))

	unit.ClearActionStack()
	if action := unit.MonsterPushAction(ai.ACTION_GUARD); action != nil {
		direction := directionFromGameplayVector_509ED0(types.Ptf(dx, dy))
		action.SetArgs(request.Origin, uint32(direction))
	}
	update.SightRange = request.SightRange
	return true
}
