package opennox

import (
	"math"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

// monsterDependencyObjectAtVisibleLocation_546E0A preserves condition 48 of
// GAME.EXE 00546A70. After CanInteract, reload the pointer at PE32 +0x0C
// and write its position at +0x04/+0x08. The ray always runs. A clear ray
// and a failed interaction together reject the condition.
func monsterDependencyObjectAtVisibleLocation_546E0A(
	monster *server.Object,
	condition *server.AIStackItem,
	canInteract func(*server.Object, *server.Object, int) bool,
	traceRay func(types.Pointf, types.Pointf, server.MapTraceFlags) bool,
) bool {
	savedTarget := condition.ArgObj(2)
	canSeeTarget := false
	if savedTarget != nil && canInteract(monster, savedTarget, 0) {
		canSeeTarget = true
		currentTargetPosition := condition.ArgObj(2).WorldPosition
		condition.Args[0] = uintptr(math.Float32bits(currentTargetPosition.X))
		condition.Args[1] = uintptr(math.Float32bits(currentTargetPosition.Y))
	}
	return !traceRay(monster.WorldPosition, condition.ArgPos(0), server.MapTraceIncludeDoors) || canSeeTarget
}
