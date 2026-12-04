package server

import "github.com/opennox/libs/types"

const monsterSeenEnemyCapacity528560 = 16

// MonsterSightFacingDot shares the forward-cone calculation in GAME.EXE
// 005286D0 and 00533360. The acquisition and strict-facing checks compare
// the resulting value differently at exactly 0.5.
func MonsterSightFacingDot(monster, target *Object) float64 {
	add, mul, div := pointOnLineAddChop53_57C8A0, pointOnLineMulChop53_57C8A0, pointOnLineDivChop53_57C8A0
	spill := pointOnLineSpill57C8A0
	dx := add(float64(target.PosVec.X), -float64(monster.PosVec.X))
	dy := add(float64(target.PosVec.Y), -float64(monster.PosVec.Y))
	storedY := float64(spill(dy))
	distance := monsterMoveForceSqrtChop53_50D50C(add(mul(dy, storedY), mul(dx, dx)))
	distance = float64(spill(add(distance, float64(float32(0.001)))))
	dir := monster.Direction1.Vec()
	return add(mul(div(dx, distance), float64(dir.X)), mul(div(storedY, distance), float64(dir.Y)))
}

// MonsterSelectEnemy528610 compares each retained distance to the previous
// best after the original binary32 store.
func (s *Server) MonsterSelectEnemy528610(monster *Object) {
	ud := monster.UpdateDataMonster()
	ud.CurrentEnemy = nil
	best := float32(100000000)
	for _, target := range ud.SeenEnemies[:ud.MonsterSeenEnemyCount528560()] {
		if target == nil {
			continue
		}
		if target == ud.PreferredEnemy {
			ud.CurrentEnemy = target
			return
		}
		if !s.IsEnemyTo(monster, target) || ObjectKillableNative528190(target) == 0 {
			continue
		}
		distance := pointDistanceSquared53(target.PosVec, monster.PosVec)
		if !(distance >= float64(best)) {
			best = pointOnLineSpill57C8A0(distance)
			ud.CurrentEnemy = target
		}
	}
}

// MonsterSeenEnemyReplacement5287B0 finds the farthest tracked target and
// compares the new target against its stored distance.
func (ud *MonsterUpdateData) MonsterSeenEnemyReplacement5287B0(origin, candidate types.Pointf) int {
	index := -1
	farthest := float32(0)
	for i, seen := range ud.SeenEnemies[:ud.MonsterSeenEnemyCount528560()] {
		if seen == nil {
			continue
		}
		distance := pointDistanceSquared53(seen.PosVec, origin)
		if distance > float64(farthest) {
			farthest = pointOnLineSpill57C8A0(distance)
			index = i
		}
	}
	if float64(farthest) > pointDistanceSquared53(candidate, origin) {
		return index
	}
	return -1
}

func (unit *Object) MonsterSightKeepsPosition5281F0(target *Object, sightRange float32) bool {
	limit := pointOnLineAddChop53_57C8A0(float64(sightRange), 30)
	limitSquared := float64(pointOnLineSpill57C8A0(pointOnLineMulChop53_57C8A0(limit, limit)))
	return !(pointDistanceSquared53(unit.PosVec, target.PosVec) > limitSquared ||
		pointDistanceSquared53(unit.PosVec, unit.PrevPos) > 1000)
}

// MonsterSeenEnemyCount528560 returns the bounded number of valid entries in
// the original GAME.EXE 16-element sight list. Keeping the byte count preserves
// the PE32 layout while SeenEnemies itself uses native-width pointers.
func (ud *MonsterUpdateData) MonsterSeenEnemyCount528560() int {
	if ud == nil {
		return 0
	}
	n := int(ud.SeenEnemyCount)
	if n > len(ud.SeenEnemies) {
		return len(ud.SeenEnemies)
	}
	return n
}

func (ud *MonsterUpdateData) MonsterSeenEnemyIndex528950(target *Object) int {
	if ud == nil || target == nil {
		return -1
	}
	for i := 0; i < ud.MonsterSeenEnemyCount528560(); i++ {
		if ud.SeenEnemies[i] == target {
			return i
		}
	}
	return -1
}

func (ud *MonsterUpdateData) MonsterHasSeenEnemy528950(target *Object) bool {
	return ud.MonsterSeenEnemyIndex528950(target) >= 0
}

// MonsterRemoveSeenEnemyAt528560 mirrors GAME.EXE 0x528560's list compaction
// and current-enemy bookkeeping. Script dispatch remains at the legacy bridge
// because it is an engine side effect rather than list state.
func (ud *MonsterUpdateData) MonsterRemoveSeenEnemyAt528560(index int) (*Object, bool) {
	if ud == nil {
		return nil, false
	}
	n := ud.MonsterSeenEnemyCount528560()
	if index < 0 || index >= n {
		return nil, false
	}
	removed := ud.SeenEnemies[index]
	if ud.CurrentEnemy == removed {
		ud.CurrentEnemy = nil
		if removed != nil {
			ud.PreviousEnemyNetCode = removed.NetCode
		}
	}
	copy(ud.SeenEnemies[index:n-1], ud.SeenEnemies[index+1:n])
	ud.SeenEnemies[n-1] = nil
	ud.SeenEnemyCount = uint8(n - 1)
	return removed, true
}

func (ud *MonsterUpdateData) MonsterAppendSeenEnemy5287B0(target *Object) bool {
	if ud == nil || target == nil {
		return false
	}
	n := ud.MonsterSeenEnemyCount528560()
	if n >= monsterSeenEnemyCapacity528560 {
		return false
	}
	ud.SeenEnemies[n] = target
	ud.SeenEnemyCount = uint8(n + 1)
	return true
}

func (ud *MonsterUpdateData) MonsterClearSeenEnemies528560() {
	if ud == nil {
		return
	}
	for i := range ud.SeenEnemies {
		ud.SeenEnemies[i] = nil
	}
	ud.SeenEnemyCount = 0
	ud.CurrentEnemy = nil
}
