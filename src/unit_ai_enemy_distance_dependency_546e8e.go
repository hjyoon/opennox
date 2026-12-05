package opennox

import "github.com/opennox/opennox/v1/server"

// monsterDependencyEnemyDistance_546E8E reads the live CurrentEnemy through
// the update cached at 00546A83. GAME.EXE retains the surface distance
// returned by 004E6C00 and reads the limit at PE32 +0x04 before FCOMP.
func monsterDependencyEnemyDistance_546E8E(monster *server.Object, update *server.MonsterUpdateData, condition *server.AIStackItem, closer bool) bool {
	currentEnemy := update.CurrentEnemy
	if currentEnemy == nil {
		return !closer // 00546B40 fails close; 00546EA1 passes far.
	}
	distance := monsterCollisionSurfaceDistance_4E6C00(monster, currentEnemy)
	distanceLimit := float64(condition.ArgF32(0))
	if closer {
		return !(distance > distanceLimit) // 00546B55: less/equal/unordered pass.
	}
	return distance >= distanceLimit // 00546EB6 tests C0 only: unordered fails.
}
