package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

type monsterActionRoamHooks5457E0 struct {
	frame              func() uint32
	tickRate           func() uint32
	random             func(int, int) int
	noticeThreat       func() int
	interestingSound   func() int
	nearestWaypoint    func(types.Pointf, byte) *Waypoint
	fallbackWaypoint   func(*Object, *types.Pointf) *Waypoint
	setDetailedPath    func(*Object, *types.Pointf)
	followDetailedPath func(*Object) bool
	moveAudio          func(*Object)
	push               func(ai.ActionType, ...any) *AIStackItem
	pop                func() int
}

func monsterWaypointValid547EE0(waypoint *Waypoint, mask byte) bool {
	return waypoint.RoamValid547EE0(mask)
}

func monsterRoamRecordWaypoint545B00(update *MonsterUpdateData, waypoint *Waypoint) {
	update.RoamRecordWaypoint545B00(waypoint)
}

func monsterRoamPreviousWaypoint545B60(update *MonsterUpdateData, mask byte) *Waypoint {
	return update.RoamPreviousWaypoint545B60(mask)
}

func monsterRoamNextWaypoint545C60(update *MonsterUpdateData, current *Waypoint, mask byte, random func(int, int) int) *Waypoint {
	if current == nil {
		return nil
	}
	count := int(current.LinkCount)
	if count > len(current.Links) {
		count = len(current.Links)
	}
	return monsterRoamNextWaypointCount545C60(update, current, mask, random, count)
}

func monsterRoamDeadEnd545BB0(unit *Object, current *Waypoint, mask byte, random func(int, int) int, pop func() int) bool {
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil {
		return false
	}
	if current == nil {
		update.DetailedPathCount = 0
	} else if monsterRoamDeadEndWaypoint545BB0(update, head, current, mask, random) {
		return true
	}
	pop()
	return false
}

// MonsterActionRoamStart545790 restores the state changes made by GAME.EXE
// 00545790 without reading the native-width update-data pointer at PE32 offset
// 748. The original routine clears only the first history slot and its cursor.
func (s *Server) MonsterActionRoamStart545790(unit *Object) {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) {
		return
	}
	unit.MonsterActionRoamStartNative545790()
}

// MonsterActionRoamCancel5457C0 clears the first argument of the active ROAM
// action using the native-width AI stack representation.
func (s *Server) MonsterActionRoamCancel5457C0(unit *Object) {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) {
		return
	}
	if unit.UpdateDataMonster().AIStackHead() != nil {
		unit.MonsterActionRoamCancelNative5457C0()
	}
}

func monsterActionRoam5457E0(unit *Object, hooks monsterActionRoamHooks5457E0) {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) {
		return
	}
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil || head.Type() != ai.ACTION_ROAM {
		return
	}

	if unit.HasModerateAggression_5343C0() || unit.Nox_xxx_monsterCanAttackAtWill_534390() {
		if hooks.noticeThreat() != 0 {
			return
		}
	}
	if update.StatusFlags.Has(object.MonStatusBot) && update.CurrentEnemy == nil &&
		unit.HasEnchant(ENCHANT_INVISIBLE) && byte(hooks.frame())&0x1f == 0 && hooks.random(0, 100) < 10 {
		hooks.push(ai.DEPENDENCY_ENEMY_FARTHER_THAN, float32(150))
		hooks.push(ai.DEPENDENCY_IS_ENCHANTED, uint32(0))
		hooks.push(ai.ACTION_WAIT, hooks.frame()+hooks.tickRate()*uint32(hooks.random(3, 10)))
		return
	}
	if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
		if enemy := update.CurrentEnemy; enemy != nil {
			hooks.push(ai.ACTION_FIGHT, enemy.WorldPosition, hooks.frame())
			return
		}
		if hooks.interestingSound() != 0 {
			return
		}
	}

	mask := byte(head.ArgU32(2))
	waypoint := (*Waypoint)(unsafe.Pointer(head.Args[0]))
	if !monsterWaypointValid547EE0(waypoint, mask) {
		waypoint = nil
		head.Args[0] = 0
	}
	if waypoint == nil {
		waypoint = hooks.nearestWaypoint(unit.WorldPosition, mask)
		if waypoint == nil && int8(mask) == -128 {
			waypoint = hooks.fallbackWaypoint(unit, &unit.WorldPosition)
		}
		head.Args[0] = uintptr(unsafe.Pointer(waypoint))
		if waypoint == nil {
			hooks.pop()
			hooks.push(ai.ACTION_WAIT, hooks.frame()+uint32(hooks.random(int(hooks.tickRate()), 2*int(hooks.tickRate()))))
			return
		}
		monsterRoamRecordWaypoint545B00(update, waypoint)
	}

	delta := waypoint.WorldPosition.Sub(unit.WorldPosition)
	if float64(delta.X*delta.X+delta.Y*delta.Y) <= 64.0 {
		if !monsterRoamDeadEnd545BB0(unit, waypoint, mask, hooks.random, hooks.pop) {
			return
		}
		update.DetailedPathFrame = 0
		waypoint = (*Waypoint)(unsafe.Pointer(head.Args[0]))
	}
	if update.DetailedPathCount == 0 {
		hooks.setDetailedPath(unit, &waypoint.WorldPosition)
	}
	if update.DetailedPathResult() == DetailedPathFallback {
		previous := monsterRoamPreviousWaypoint545B60(update, mask)
		if previous == nil {
			hooks.pop()
			return
		}
		if !monsterRoamDeadEnd545BB0(unit, previous, mask, hooks.random, hooks.pop) {
			return
		}
	}
	if hooks.followDetailedPath(unit) {
		update.DetailedPathCount = 0
	}
	hooks.moveAudio(unit)
}

// followMonsterDetailedPath_50D3B0 chooses a visible path point, faces its
// segment, and applies movement force. It returns true on reaching the last point.
func followMonsterDetailedPath_50D3B0(unit *Object, trace func(types.Pointf, types.Pointf, MapTraceFlags) bool) bool {
	update := unit.UpdateDataMonster()
	if update.DetailedPathCount == 0 {
		return false
	}
	// 0050D3CC caches the trace origin, but 0050D42A reads the live unit
	// position after each callback. Retain the entry update-data pointer too.
	traceOrigin := unit.WorldPosition
	pathCount := int(int32(update.DetailedPathCount))
	if pathCount > len(update.DetailedPathPoints) {
		pathCount = len(update.DetailedPathPoints)
	}
	firstPointIndex := int(int32(update.DetailedPathIndex))
	if firstPointIndex >= pathCount || firstPointIndex < 0 {
		update.DetailedPathCount = 0
		return false
	}

	selectedPointIndex := -1
	lastNearbyPointIndex := -1
	bestDistanceSquared := float32(10000000.0)
	// 0050D48E reloads the signed point count after every ray trace.
	for pointIndex := firstPointIndex; pointIndex < len(update.DetailedPathPoints) && pointIndex < int(int32(update.DetailedPathCount)); pointIndex++ {
		point := update.DetailedPathPoints[pointIndex]
		if !trace(traceOrigin, point, MapTraceIgnoreWindows|MapTraceIgnoreTouchActivatedSecrets) {
			continue
		}
		// 0050D42A..0050D480 retains precision-53 / ToZero differences,
		// Y-square then X-square and the sum; only the best distance spills.
		dx := monsterMoveToRunAddChop53_544434(float64(point.X), -float64(unit.WorldPosition.X))
		dy := monsterMoveToRunAddChop53_544434(float64(point.Y), -float64(unit.WorldPosition.Y))
		ySquare := monsterMoveToRunSquareChop53_544434(dy)
		xSquare := monsterMoveToRunSquareChop53_544434(dx)
		distanceSquared := monsterMoveToRunAddChop53_544434(ySquare, xSquare)
		if distanceSquared > 64.0 {
			if selectedPointIndex < 0 || float64(bestDistanceSquared) > distanceSquared {
				bestDistanceSquared = float32(monsterMoveToRunSpill544440(distanceSquared))
				selectedPointIndex = pointIndex
			}
			continue
		}
		if pointIndex == int(int32(update.DetailedPathCount))-1 {
			update.DetailedPathCount = 0
			return true
		}
		lastNearbyPointIndex = pointIndex
	}
	if selectedPointIndex < 0 {
		if lastNearbyPointIndex < 0 {
			update.DetailedPathCount = 0
			return false
		}
		selectedPointIndex = lastNearbyPointIndex
	}

	// 0050D4DA publishes the scalar debug cursor before the cached path cursor.
	*memmap.PtrUint32(0x5D4594, selectedDetailedPathPointOffset_81AEB0) = uint32(selectedPointIndex)
	update.DetailedPathIndex = uint32(selectedPointIndex)
	// 0050D4EF spills X, but 0050D4FA retains Y after also spilling it.
	// The length uses retained-Y * spilled-Y, not two spilled squares.
	dx := monsterMoveToRunSpill544440(monsterMoveToRunAddChop53_544434(float64(update.DetailedPathPoints[selectedPointIndex].X), -float64(unit.WorldPosition.X)))
	dyRetained := monsterMoveToRunAddChop53_544434(float64(update.DetailedPathPoints[selectedPointIndex].Y), -float64(unit.WorldPosition.Y))
	dy := monsterMoveToRunSpill544440(dyRetained)
	ySquare := monsterMoveForceMulChop53_50D4FE(dyRetained, dy)
	xSquare := monsterMoveToRunSquareChop53_544434(dx)
	square := monsterMoveToRunAddChop53_544434(ySquare, xSquare)
	root := monsterMoveForceSqrtChop53_50D50C(square)
	distance := monsterMoveToRunSpill544440(monsterMoveToRunAddChop53_544434(root, monsterMoveDistanceBias50D3B0))
	// Slot zero deliberately uses slot one even for a one-point path.
	from, to := update.DetailedPathPoints[0], update.DetailedPathPoints[1]
	if selectedPointIndex > 0 {
		from, to = update.DetailedPathPoints[selectedPointIndex-1], update.DetailedPathPoints[selectedPointIndex]
	}
	segment := types.Ptf(
		float32(monsterMoveToRunSpill544440(monsterMoveToRunAddChop53_544434(float64(to.X), -float64(from.X)))),
		float32(monsterMoveToRunSpill544440(monsterMoveToRunAddChop53_544434(float64(to.Y), -float64(from.Y)))),
	)
	// 0050D549 calls 00509ED0 in the gameplay precision-53 / ToZero
	// environment. The shared DirFromVec models default nearest-even;
	// using it here rounds the final 00419A70 FISTP up for some segments.
	angle := math.Atan2(float64(segment.Y), float64(segment.X))
	angle = monsterMoveToRunAddChop53_544434(angle, float64(math.Float32frombits(boomDirectionTauBits509ED0)))
	angle = monsterMoveForceMulChop53_50D4FE(angle, float64(math.Float32frombits(boomDirectionScaleBits509ED0)))
	angle = monsterMoveToRunAddChop53_544434(angle, float64(math.Float32frombits(boomDirectionHalfBits509ED0)))
	directionInput := monsterMoveToRunSpill544440(angle)
	direction := Dir16(0)
	if directionInput >= -2147483648.0 && directionInput < 2147483648.0 {
		// The original modulo-256 suffix also maps integer-indefinite to 0.
		direction = Dir16(uint8(int32(directionInput)))
	}
	unit.FacingDirection = direction
	unit.NextFacingDirection = direction
	speed := float64(unit.MovementSpeed)
	if update.StatusFlags.Has(object.MonStatusRunning) && update.MonsterDef != nil {
		speed = monsterMoveForceMulChop53_50D4FE(float64(update.MonsterDef.RunSpeedMultiplier), speed)
	}
	unit.MovementForce.X = float32(monsterMoveToRunSpill544440(monsterMoveForceDivChop53_50D581(monsterMoveForceMulChop53_50D4FE(speed, dx), distance)))
	unit.MovementForce.Y = float32(monsterMoveToRunSpill544440(monsterMoveForceDivChop53_50D581(monsterMoveForceMulChop53_50D4FE(speed, dy), distance)))
	return false
}

// MonsterActionRoam5457E0 binds the native-width restoration of GAME.EXE
// 005457E0 to the live pathfinder and AI services.
func (s *Server) MonsterActionRoam5457E0(unit *Object, interestingSound func(*Object) int, fallbackWaypoint func(*Object, *types.Pointf) *Waypoint, setDetailedPath func(*Object, *types.Pointf)) {
	monsterActionRoam5457E0(unit, monsterActionRoamHooks5457E0{
		frame:            s.Frame,
		tickRate:         s.TickRate,
		random:           s.Rand.Logic.IntClamp,
		noticeThreat:     unit.ReactToRecentDamage_545E60,
		interestingSound: func() int { return interestingSound(unit) },
		nearestWaypoint: func(pos types.Pointf, mask byte) *Waypoint {
			return s.FindNearestVisibleWaypoint_518460(pos, mask, true)
		},
		fallbackWaypoint: fallbackWaypoint,
		setDetailedPath:  setDetailedPath,
		followDetailedPath: func(unit *Object) bool {
			return followMonsterDetailedPath_50D3B0(unit, s.MapTraceRay)
		},
		moveAudio: s.monsterMoveAudio534030,
		push:      unit.MonsterPushAction,
		pop:       unit.MonsterPopAction,
	})
}
