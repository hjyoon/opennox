package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// MonsterActionRunStart534750 and MonsterActionRunEnd534780 restore the two
// status-bit helpers used by FLEE and return-to-home actions.
func monsterActionRunStart534750(unit *Object) uint32 {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	update := (*MonsterUpdateData)(unit.UpdateData)
	if !update.StatusFlags.Has(object.MonStatusNeverRun) {
		update.StatusFlags |= object.MonStatusRunning
	}
	return uint32(update.StatusFlags)
}

func monsterActionRunEnd534780(unit *Object) uint32 {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	update := (*MonsterUpdateData)(unit.UpdateData)
	if !update.StatusFlags.Has(object.MonStatusAlwaysRun) {
		update.StatusFlags &^= object.MonStatusRunning
	}
	return uint32(update.StatusFlags)
}

func (s *Server) MonsterActionRunStart534750(unit *Object) uint32 {
	return monsterActionRunStart534750(unit)
}

func (s *Server) MonsterActionRunEnd534780(unit *Object) uint32 {
	return monsterActionRunEnd534780(unit)
}

func (s *Server) StartMonsterFlee_544740(unit *Object) uint32 {
	return s.MonsterActionRunStart534750(unit)
}

func (s *Server) EndMonsterFlee_544750(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

func (s *Server) StartMonsterReturnToHome_544920(unit *Object) uint32 {
	return s.MonsterActionRunStart534750(unit)
}

func (s *Server) EndMonsterReturnToHome_544930(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

func (s *Server) CancelMonsterReturnToHome_544940(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

func (s *Server) StartMonsterRetreatToMaster_5456B0(unit *Object) uint32 {
	return s.MonsterActionRunStart534750(unit)
}

func (s *Server) EndMonsterRetreatToMaster_5456C0(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

func (s *Server) EndMonsterEscort_546410(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

func (s *Server) CancelMonsterEscort_546420(unit *Object) uint32 {
	return s.MonsterActionRunEnd534780(unit)
}

type monsterActionFleeHooks544760 struct {
	frame              func() uint32
	tickRate           func() uint32
	generatePath       func([]types.Pointf, *Object, *types.Pointf) int
	followDetailedPath func(*Object) bool
	moveAudio          func(*Object)
	pop                func() int
	trySpell           func(*Object, *MonsterUpdateData)
}

// monsterActionFlee544760 preserves GAME.EXE 00544760, including movement
// after spell selection. The entry update and action stay cached across calls.
func monsterActionFlee544760(unit *Object, hooks monsterActionFleeHooks544760) {
	if unit == nil || unit.UpdateData == nil || hooks.pop == nil {
		return
	}
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil || head.Type() != ai.ACTION_FLEE {
		return
	}
	if !(unit.BaseMovementSpeed >= 0.0099999998) {
		hooks.pop()
		return
	}
	if enemy := update.CurrentEnemy; enemy != nil {
		head.SetArgs(enemy.WorldPosition)
		// 005447BB–005447E8 compares the distance and radius at x87
		// precision 53 with round-toward-zero and no binary32 stores.
		radiusSquared := monsterMoveToRunSquareChop53_544434(float64(update.FleeRange))
		if radiusSquared > pointDistanceSquared53(enemy.WorldPosition, unit.WorldPosition) &&
			hooks.frame()-update.DetailedPathFrame > hooks.tickRate()/2 {
			update.DetailedPathCount = 0
		}
		if hooks.trySpell != nil {
			hooks.trySpell(unit, update)
		}
	}
	frame := hooks.frame()
	if update.DetailedPathCount != 0 && frame-update.DetailedPathFrame > 2*hooks.tickRate() {
		update.DetailedPathCount = 0
		frame = hooks.frame()
	}
	move := update.DetailedPathCount != 0 || frame-update.DetailedPathFrame <= 10
	if !move && hooks.generatePath != nil {
		target := head.ArgPos(0)
		count := hooks.generatePath(update.DetailedPathPoints[:], unit, &target)
		head.SetArgs(target)
		update.DetailedPathCount = uint32(count)
		update.DetailedPathFrame = hooks.frame()
		update.DetailedPathIndex = 0
		move = count > 1
		if !move {
			head.SetArgs(unit.WorldPosition)
		}
	}
	if move {
		if hooks.followDetailedPath != nil && hooks.followDetailedPath(unit) {
			update.DetailedPathCount = 0
		}
		if hooks.moveAudio != nil {
			hooks.moveAudio(unit)
		}
	}
}

// MonsterActionFlee544760 binds the FLEE action to the live retreat
// pathfinder and native movement implementation.
func (s *Server) MonsterActionFlee544760(unit *Object, generatePath func([]types.Pointf, *Object, *types.Pointf) int) {
	monsterActionFlee544760(unit, monsterActionFleeHooks544760{
		frame:              s.Frame,
		tickRate:           s.TickRate,
		generatePath:       generatePath,
		followDetailedPath: func(unit *Object) bool { return followMonsterDetailedPath_50D3B0(unit, s.MapTraceRay) },
		moveAudio:          s.monsterMoveAudio534030,
		pop:                unit.MonsterPopAction,
		trySpell:           s.monsterFleeTrySpell544760,
	})
}
