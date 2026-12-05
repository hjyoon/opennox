package opennox

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 00546D34 keeps each difference, Y-square, X-square and sum in
// x87 registers. Gameplay uses 53-bit precision and rounds toward zero.
// All finite binary32 coordinate differences and squares fit in binary64.
func monsterDependencyCenterDistanceSquared_546D34(monster, target *server.Object) float64 {
	horizontalDelta := aiDependencyAddChop53_546B63(float64(target.WorldPosition.X), -float64(monster.WorldPosition.X))
	verticalDelta := aiDependencyAddChop53_546B63(float64(target.WorldPosition.Y), -float64(monster.WorldPosition.Y))
	ySquare := aiDependencySquareChop53_546B63(verticalDelta)
	xSquare := aiDependencySquareChop53_546B63(horizontalDelta)
	return aiDependencyAddChop53_546B63(ySquare, xSquare)
}

// Condition 60 (table entry 005470E4) reads the previous target at PE32
// +0x04 before reading CurrentEnemy from the cached update. The previous
// target must exist. A missing current enemy or an ordered distance at
// least as large as the previous target's satisfies the condition.
func monsterDependencyHasNoCloserEnemy_546D1B(monster *server.Object, update *server.MonsterUpdateData, condition *server.AIStackItem) bool {
	previousTarget := condition.ArgObj(0)
	if previousTarget == nil {
		return false
	}
	currentEnemy := update.CurrentEnemy
	if currentEnemy == nil {
		return true
	}
	previousDistanceSquared := monsterDependencyCenterDistanceSquared_546D34(monster, previousTarget)
	currentDistanceSquared := monsterDependencyCenterDistanceSquared_546D34(monster, currentEnemy)
	return currentDistanceSquared >= previousDistanceSquared
}
