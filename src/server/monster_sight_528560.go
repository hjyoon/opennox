package server

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
)

const monsterSightScanOverrideOffset_833B18 = 0x25F584

// MonsterSightScanOverrideFrame_833B18 is the frame that bypasses the scheduled
// scan deadline at GAME.EXE 005283B2.
func MonsterSightScanOverrideFrame_833B18() uint32 {
	return memmap.Uint32(0x5D4594, monsterSightScanOverrideOffset_833B18)
}

// SetMonsterSightScanOverrideFrame_833B18 writes the slot used by GAME.EXE
// 005281D6 and 005281E5 (PE32 file offsets 0x1281D6 and 0x1281E5).
func SetMonsterSightScanOverrideFrame_833B18(frame uint32) {
	*memmap.PtrUint32(0x5D4594, monsterSightScanOverrideOffset_833B18) = frame
}

// MonsterSightFacingDot shares the forward-cone calculation in GAME.EXE
// 005286D0 and 00533360. The acquisition and strict-facing checks compare
// the resulting value differently at exactly 0.5.
func MonsterSightFacingDot(monster, target *Object) float64 {
	add, mul, div := pointOnLineAddChop53_57C8A0, pointOnLineMulChop53_57C8A0, pointOnLineDivChop53_57C8A0
	spill := pointOnLineSpill57C8A0
	deltaX := add(float64(target.WorldPosition.X), -float64(monster.WorldPosition.X))
	deltaY := add(float64(target.WorldPosition.Y), -float64(monster.WorldPosition.Y))
	storedDeltaY := float64(spill(deltaY))
	distance := monsterMoveForceSqrtChop53_50D50C(add(mul(deltaY, storedDeltaY), mul(deltaX, deltaX)))
	distance = float64(spill(add(distance, float64(float32(0.001)))))
	facing := monster.FacingDirection.Vec()
	return add(mul(div(deltaX, distance), float64(facing.X)), mul(div(storedDeltaY, distance), float64(facing.Y)))
}

// MonsterSelectEnemy528610 gives the preferred target priority as in GAME.EXE
// 00528610 (PE32 file offset 0x128610). The best eligible squared distance
// is stored as binary32 before the next comparison.
func (world *Server) MonsterSelectEnemy528610(monster *Object) {
	update := monster.UpdateDataMonster()
	update.CurrentEnemy = nil
	bestDistanceSquared := float32(100000000)
	for targetIndex := 0; targetIndex < update.SightTargetCount_528560(); targetIndex++ {
		target := update.SightTargets[targetIndex]
		if target == nil {
			continue
		}
		if target == update.PreferredEnemy {
			update.CurrentEnemy = target
			return
		}
		if !world.IsEnemyTo(monster, target) {
			continue
		}
		target = update.SightTargets[targetIndex] // GAME.EXE 00528660.
		if target == nil || ObjectKillableNative528190(target) == 0 {
			continue
		}
		target = update.SightTargets[targetIndex] // GAME.EXE 0052866F.
		if target == nil {
			continue
		}
		distanceSquared := pointDistanceSquared53(target.WorldPosition, monster.WorldPosition)
		if !(distanceSquared >= float64(bestDistanceSquared)) {
			bestDistanceSquared = pointOnLineSpill57C8A0(distanceSquared)
			update.CurrentEnemy = target
		}
	}
}

// SightTargetReplacementIndex_5287B0 compares a new target against the
// farthest stored distance in GAME.EXE 005287B0 (PE32 file offset 0x1287B0).
func (update *MonsterUpdateData) SightTargetReplacementIndex_5287B0(origin, candidate types.Pointf) int {
	replacementIndex := -1
	farthestDistanceSquared := float32(0)
	for targetIndex, retainedTarget := range update.SightTargets[:update.SightTargetCount_528560()] {
		if retainedTarget == nil {
			continue
		}
		distanceSquared := pointDistanceSquared53(retainedTarget.WorldPosition, origin)
		if distanceSquared > float64(farthestDistanceSquared) {
			farthestDistanceSquared = pointOnLineSpill57C8A0(distanceSquared)
			replacementIndex = targetIndex
		}
	}
	if float64(farthestDistanceSquared) > pointDistanceSquared53(candidate, origin) {
		return replacementIndex
	}
	return -1
}

func (unit *Object) MonsterSightKeepsPosition5281F0(target *Object, sightRange float32) bool {
	retentionDistance := pointOnLineAddChop53_57C8A0(float64(sightRange), 30)
	retentionDistanceSquared := float64(pointOnLineSpill57C8A0(pointOnLineMulChop53_57C8A0(retentionDistance, retentionDistance)))
	return !(pointDistanceSquared53(unit.WorldPosition, target.WorldPosition) > retentionDistanceSquared ||
		pointDistanceSquared53(unit.WorldPosition, unit.PreviousPosition) > 1000)
}

// SightTargetCount_528560 bounds the count read by GAME.EXE 005285D1.
// The byte count is followed by the 16-entry native pointer list.
func (update *MonsterUpdateData) SightTargetCount_528560() int {
	if update == nil {
		return 0
	}
	targetCount := int(update.SightTargetCount)
	if targetCount > len(update.SightTargets) {
		return len(update.SightTargets)
	}
	return targetCount
}

// SightTargetIndex_528950 searches the list by pointer as in GAME.EXE
// 00528950 (PE32 file offset 0x128950).
func (update *MonsterUpdateData) SightTargetIndex_528950(target *Object) int {
	if update == nil || target == nil {
		return -1
	}
	for targetIndex := 0; targetIndex < update.SightTargetCount_528560(); targetIndex++ {
		if update.SightTargets[targetIndex] == target {
			return targetIndex
		}
	}
	return -1
}

func (update *MonsterUpdateData) HasSightTarget_528950(target *Object) bool {
	return update.SightTargetIndex_528950(target) >= 0
}

// RemoveSightTargetAt_528560 compacts the list and retains the previous
// target's network code, as in GAME.EXE 00528560 (PE32 file offset 0x128560).
// The engine dispatches the loss callback before calling this helper.
func (update *MonsterUpdateData) RemoveSightTargetAt_528560(targetIndex int) (*Object, bool) {
	if update == nil {
		return nil, false
	}
	targetCount := update.SightTargetCount_528560()
	if targetIndex < 0 || targetIndex >= targetCount {
		return nil, false
	}
	removed := update.SightTargets[targetIndex]
	if update.CurrentEnemy == removed {
		update.CurrentEnemy = nil
		if removed != nil {
			update.PreviousEnemyNetCode = removed.NetCode
		}
	}
	copy(update.SightTargets[targetIndex:targetCount-1], update.SightTargets[targetIndex+1:targetCount])
	// Release the Go reference in the slot beyond the active list.
	update.SightTargets[targetCount-1] = nil
	update.SightTargetCount = uint8(targetCount - 1)
	return removed, true
}

func (update *MonsterUpdateData) AppendSightTarget_5287B0(target *Object) bool {
	if update == nil || target == nil {
		return false
	}
	targetCount := update.SightTargetCount_528560()
	if targetCount >= len(update.SightTargets) {
		return false
	}
	update.SightTargets[targetCount] = target
	update.SightTargetCount = uint8(targetCount + 1)
	return true
}

// ClearSightTargets_4D1F00 clears sight for the map transition that resets the
// current target and count at GAME.EXE 004D1EF4 and 004D1F00.
func (update *MonsterUpdateData) ClearSightTargets_4D1F00() {
	if update == nil {
		return
	}
	clear(update.SightTargets[:])
	update.SightTargetCount = 0
	update.CurrentEnemy = nil
}

// Deprecated: Use SightTargetCount_528560.
func (update *MonsterUpdateData) MonsterSeenEnemyCount528560() int {
	return update.SightTargetCount_528560()
}

// Deprecated: Use SightTargetIndex_528950.
func (update *MonsterUpdateData) MonsterSeenEnemyIndex528950(target *Object) int {
	return update.SightTargetIndex_528950(target)
}

// Deprecated: Use HasSightTarget_528950.
func (update *MonsterUpdateData) MonsterHasSeenEnemy528950(target *Object) bool {
	return update.HasSightTarget_528950(target)
}

// Deprecated: Use SightTargetReplacementIndex_5287B0.
func (update *MonsterUpdateData) MonsterSeenEnemyReplacement5287B0(origin, candidate types.Pointf) int {
	return update.SightTargetReplacementIndex_5287B0(origin, candidate)
}

// Deprecated: Use RemoveSightTargetAt_528560.
func (update *MonsterUpdateData) MonsterRemoveSeenEnemyAt528560(targetIndex int) (*Object, bool) {
	return update.RemoveSightTargetAt_528560(targetIndex)
}

// Deprecated: Use AppendSightTarget_5287B0.
func (update *MonsterUpdateData) MonsterAppendSeenEnemy5287B0(target *Object) bool {
	return update.AppendSightTarget_5287B0(target)
}

// Deprecated: Use ClearSightTargets_4D1F00.
func (update *MonsterUpdateData) MonsterClearSeenEnemies528560() {
	update.ClearSightTargets_4D1F00()
}
