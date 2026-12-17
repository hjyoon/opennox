package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const selectedDetailedPathPointOffset_81AEB0 = 0x81AEB0 - 0x5D4594

// SelectedDetailedPathPoint_50D210 returns the point marked by the AI debug
// overlay at 00476282.
func SelectedDetailedPathPoint_50D210() int {
	return int(memmap.Int32(0x5D4594, selectedDetailedPathPointOffset_81AEB0))
}

type monsterWaypointPathStatus547F70 uint8

const (
	monsterWaypointPathOK547F70 monsterWaypointPathStatus547F70 = iota
	monsterWaypointPathTooLong547F70
	monsterWaypointPathNotFound547F70
)

const (
	waypointRouteHistoryLimit_834218 = 256
	monsterMoveDistanceBias50D3B0    = 0.009999999776482582
	aiPathDebugBufferOffset_833C50   = 0x833C50 - 0x5D4594
)

// writeAIPathDebug_5341A0 stores the fixed path diagnostics as C strings.
func writeAIPathDebug_5341A0(message string) {
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		buffer := memmap.Slice(0x5D4594, aiPathDebugBufferOffset_833C50)
		copy(buffer, message)
		buffer[len(message)] = 0
	}
}

// buildWaypointRoute_547F70 is the native-width counterpart of
// GAME.EXE 00547F70. The parents map replaces the original visit generation
// and the PE32 parent link. The frontier slices replace the PE32 next link.
// The three corresponding fields in Waypoint preserve the original layout.
//
// Each breadth layer is processed in the original order: newly discovered
// nodes are prepended to the next frontier. The PE32 routine also writes a
// seventeenth pointer before noticing that its nominal 16-entry output is
// full. This implementation intentionally preserves the returned prefix and
// status, but never writes beyond out.
func buildWaypointRoute_547F70(start, end *Waypoint, out []*Waypoint, mask byte) (int, monsterWaypointPathStatus547F70) {
	if !monsterWaypointValid547EE0(start, mask) || !monsterWaypointValid547EE0(end, mask) {
		return 0, monsterWaypointPathNotFound547F70
	}

	parents := map[*Waypoint]*Waypoint{start: nil}
	frontier := []*Waypoint{start}
	for len(frontier) != 0 {
		discovered := make([]*Waypoint, 0)
		for _, waypoint := range frontier {
			if waypoint == end {
				// 00548078 collects at most 256 nodes starting at the
				// destination, then 005480B3 copies them in reverse order.
				var reversed [waypointRouteHistoryLimit_834218]*Waypoint
				length := 0
				for current := waypoint; current != nil && length < len(reversed); current = parents[current] {
					reversed[length] = current
					length++
				}
				if length == len(reversed) {
					writeAIPathDebug_5341A0("BuildWaypointPath: Node list exceeded internal buffer.\n")
				}
				count := min(length, len(out))
				for i := range out[:count] {
					out[i] = reversed[length-1-i]
				}
				if count != length {
					writeAIPathDebug_5341A0("BuildWaypointPath: Node list too long.\n")
					return count, monsterWaypointPathTooLong547F70
				}
				return count, monsterWaypointPathOK547F70
			}

			count := int(waypoint.LinkCount)
			if count > len(waypoint.Links) {
				count = len(waypoint.Links)
			}
			for i := 0; i < count; i++ {
				next := waypoint.Links[i].Waypoint
				if _, visited := parents[next]; visited || !monsterWaypointValid547EE0(next, mask) {
					continue
				}
				parents[next] = waypoint
				discovered = append(discovered, next)
			}
		}
		frontier = frontier[:0]
		for i := len(discovered) - 1; i >= 0; i-- {
			frontier = append(frontier, discovered[i])
		}
	}
	return 0, monsterWaypointPathNotFound547F70
}

// buildMonsterWaypointRoute_50D2A0 preserves the target snapshot and
// waypoint cursor written by GAME.EXE 0050D2A0. findWaypoint corresponds to
// 0050CB20 and is invoked source-first, target-second just like 00547F20.
func buildMonsterWaypointRoute_50D2A0(unit *Object, target types.Pointf, findWaypoint func(*Object, *types.Pointf) *Waypoint) (int, monsterWaypointPathStatus547F70, bool) {
	if unit == nil || unit.UpdateData == nil {
		return 0, monsterWaypointPathOK547F70, false
	}
	update := unit.UpdateDataMonster()
	update.WaypointTargetXBits = math.Float32bits(target.X)
	update.WaypointTargetYBits = math.Float32bits(target.Y)
	count := 0
	status := monsterWaypointPathOK547F70
	searchedWaypointGraph := false
	if findWaypoint != nil {
		start := findWaypoint(unit, &unit.WorldPosition)
		end := findWaypoint(unit, &target)
		if start != nil && end != nil && start != end {
			count, status = buildWaypointRoute_547F70(start, end, update.Waypoints[:], 0x80)
			searchedWaypointGraph = true
		}
	}
	update.WaypointCount = uint32(count)
	update.WaypointIndex = 0
	return count, status, searchedWaypointGraph
}

type monsterMovementHooks50D5A0 struct {
	frame                      func() uint32
	trace                      func(types.Pointf, types.Pointf, MapTraceFlags) bool
	findWaypoint               func(*Object, *types.Pointf) *Waypoint
	recordWaypointSearchResult func(monsterWaypointPathStatus547F70)
	setDetailedPath            func(*Object, *types.Pointf)
	followDetailedPath         func(*Object) bool
}

// advanceMonsterWaypointRoute_50D2E0 advances the waypoint route and hands
// the current node to the detailed pathfinder.
func advanceMonsterWaypointRoute_50D2E0(unit *Object, hooks monsterMovementHooks50D5A0) bool {
	if unit == nil || unit.UpdateData == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	if update.WaypointCount != 0 && update.DetailedPathCount == 0 {
		count := int(update.WaypointCount)
		index := int(update.WaypointIndex)
		if count > len(update.Waypoints) || index < 0 || index >= count {
			update.WaypointCount = 0
			return false
		}
		waypoint := update.Waypoints[index]
		if waypoint == nil {
			update.WaypointCount = 0
			return false
		}
		// 0050D305..0050D325 retain both differences and squares at
		// x87 precision 53 with chop rounding; there is no binary32 spill.
		// 0050D329 tests only x87 C0 after FCOMP. Unordered values set C0,
		// so a NaN follows the same branch as a waypoint inside eight units.
		if !(pointDistanceSquared53(waypoint.WorldPosition, unit.WorldPosition) >= 64) {
			if index == count-1 {
				update.WaypointCount = 0
				return true
			}
			index++
			update.WaypointIndex = uint32(index)
			waypoint = update.Waypoints[index]
			if waypoint == nil {
				update.WaypointCount = 0
				return false
			}
		}
		if hooks.setDetailedPath != nil {
			hooks.setDetailedPath(unit, &waypoint.WorldPosition)
		}
		// 0050D37E and 0050D385 replace the last occupied point with the
		// exact waypoint. An empty result has no point to replace.
		if count := update.DetailedPathCount; update.DetailedPathResult() == DetailedPathComplete &&
			count > 0 && count <= uint32(len(update.DetailedPathPoints)) {
			update.DetailedPathPoints[count-1] = waypoint.WorldPosition
		}
	}
	return hooks.followDetailedPath != nil && hooks.followDetailedPath(unit) && update.DetailedPathResult() == DetailedPathFallback
}

// moveMonsterTowardTarget_50D5A0 follows a detailed path and looks up an
// intermediate waypoint route when the direct ray is blocked.
func moveMonsterTowardTarget_50D5A0(unit *Object, target types.Pointf, hooks monsterMovementHooks50D5A0) bool {
	if unit == nil || unit.UpdateData == nil || hooks.frame == nil || hooks.trace == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	// 0050D5BA..0050D5EB retain the differences and both squares at
	// precision 53 with chop rounding; unlike 0050D3B0, there is no
	// binary32 spill. Preserve Y-square, X-square, sum and square-root order.
	square := pointDistanceSquared53(target, unit.WorldPosition)
	distance := monsterMoveForceSqrtChop53_50D50C(square)
	biasedDistance := monsterMoveToRunAddChop53_544434(distance, monsterMoveDistanceBias50D3B0)
	// 0050D5F3 tests C0|C3 after comparing against eight. The x87
	// unordered result therefore shares the original arrival branch.
	if math.IsNaN(biasedDistance) || biasedDistance <= 8.0 {
		return true
	}

	// GAME.EXE 0050D621 maps the airborne object flag to the ray's ignore-windows bit.
	var traceFlags MapTraceFlags
	if unit.ObjFlags.Has(object.FlagAirborne) {
		traceFlags = MapTraceIgnoreWindows
	}
	directPathClear := hooks.trace(unit.WorldPosition, target, traceFlags)
	switch {
	case directPathClear:
		if update.DetailedPathCount == 0 || hooks.frame()-update.DetailedPathFrame > 10 &&
			pointDistanceSquared53(update.DetailedPathTarget, target) > 2500 {
			if hooks.setDetailedPath != nil {
				hooks.setDetailedPath(unit, &target)
			}
		}
	case update.DetailedPathCount == 0:
		lastWaypointTarget := types.Pointf{
			X: math.Float32frombits(update.WaypointTargetXBits),
			Y: math.Float32frombits(update.WaypointTargetYBits),
		}
		if update.WaypointCount == 0 || hooks.frame()-update.DetailedPathFrame > 10 &&
			pointDistanceSquared53(lastWaypointTarget, target) > 10000 {
			_, result, searchedWaypointGraph := buildMonsterWaypointRoute_50D2A0(unit, target, hooks.findWaypoint)
			if searchedWaypointGraph && hooks.recordWaypointSearchResult != nil {
				hooks.recordWaypointSearchResult(result)
			}
		}
		if update.WaypointCount == 0 {
			writeAIPathDebug_5341A0(" ** Waypoint path failed, doing detailed path\n")
			if hooks.setDetailedPath != nil {
				hooks.setDetailedPath(unit, &target)
			}
		}
	}

	if update.WaypointCount != 0 {
		if advanceMonsterWaypointRoute_50D2E0(unit, hooks) {
			update.DetailedPathCount = 0
			update.WaypointCount = 0
			return true
		}
		return false
	}
	if update.DetailedPathCount != 0 && hooks.followDetailedPath != nil && hooks.followDetailedPath(unit) {
		update.DetailedPathCount = 0
		return true
	}
	return false
}
