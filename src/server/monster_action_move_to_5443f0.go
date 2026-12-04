package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

type monsterActionMoveToHooks5443F0 struct {
	frame       func() uint32
	tickRate    func() uint32
	random      func(int, int) int
	setMovePath func(*Object, types.Pointf) bool
	pathReset   func() bool
	moveAudio   func(*Object)
	push        func(ai.ActionType, ...any) *AIStackItem
	pop         func() int
}

func monsterActionPrevious5443F0(update *MonsterUpdateData) ai.ActionType {
	return update.MonsterActionPrevious50A040()
}

func monsterActionMoveToForAction5443F0(unit *Object, action ai.ActionType, hooks monsterActionMoveToHooks5443F0) bool {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) ||
		hooks.frame == nil || hooks.tickRate == nil || hooks.random == nil ||
		hooks.setMovePath == nil || hooks.push == nil || hooks.pop == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	head := update.AIStackHead()
	if head == nil || head.Type() != action {
		return false
	}
	if !(unit.SpeedBase >= 0.0099999998) {
		hooks.pop()
		return true
	}
	target := head.ArgPos(0)
	if monsterActionPrevious5443F0(update) == ai.ACTION_ESCORT {
		switch monsterMoveToRunBand544434(unit.PosVec, target, update.FollowRange) {
		case -1:
			if !update.StatusFlags.Has(object.MonStatusAlwaysRun) {
				update.StatusFlags &^= object.MonStatusRunning
			}
		case 1:
			if !update.StatusFlags.Has(object.MonStatusNeverRun) {
				update.StatusFlags |= object.MonStatusRunning
			}
		}
	}
	if hooks.setMovePath(unit, target) {
		status := byte(update.DetailedPathStatus)
		frame := hooks.frame()
		retry := status == 2 || status == 1 && frame-update.PathRetryFrame < 5*hooks.tickRate()
		if status == 1 {
			update.PathRetryFrame = frame
		}
		pathReset := false
		if status == 0 && hooks.pathReset != nil {
			pathReset = hooks.pathReset()
		}
		if status == 0 && !pathReset && head.ArgObj(2) == nil {
			unit.Direction2 = DirFromVec(head.ArgPos(0).Sub(unit.PosVec))
			hooks.pop()
		}
		if retry {
			if timed := hooks.push(ai.DEPENDENCY_TIME); timed != nil {
				fps := hooks.tickRate()
				delay := hooks.random(int(int32(2*fps)), int(int32(4*fps)))
				timed.SetArgs(hooks.frame() + uint32(delay))
			}
			hooks.push(ai.ACTION_RANDOM_WALK)
			update.StatusFlags |= object.MonStatusFrustrated
		}
		if byte(update.DetailedPathStatus) != 0 {
			if waited := hooks.push(ai.ACTION_WAIT); waited != nil {
				fps := hooks.tickRate()
				delay := hooks.random(int(fps>>1), int(int32(fps)))
				waited.SetArgs(hooks.frame() + uint32(delay))
			}
		}
	}
	if hooks.moveAudio != nil {
		hooks.moveAudio(unit)
	}
	return true
}

func monsterActionMoveTo5443F0(unit *Object, hooks monsterActionMoveToHooks5443F0) bool {
	return monsterActionMoveToForAction5443F0(unit, ai.ACTION_MOVE_TO, hooks)
}

// monsterActionMoveToHome544950 is the original 00544950 wrapper expressed
// without its PE32 int parameter. Its update body is exactly 005443F0, but the
// dispatch admission remains ACTION_MOVE_TO_HOME.
func monsterActionMoveToHome544950(unit *Object, hooks monsterActionMoveToHooks5443F0) bool {
	return monsterActionMoveToForAction5443F0(unit, ai.ACTION_MOVE_TO_HOME, hooks)
}

// MonsterActionMoveTo5443F0 binds GAME.EXE 005443F0 to native Object,
// MonsterUpdateData, and AI-stack pointers.
func (s *Server) monsterActionMoveToHooks5443F0(unit *Object, findWaypoint func(*Object, *types.Pointf) *Waypoint, setDetailedPath func(*Object, *types.Pointf)) monsterActionMoveToHooks5443F0 {
	return monsterActionMoveToHooks5443F0{
		frame:    s.Frame,
		tickRate: s.TickRate,
		random:   s.Rand.Logic.IntClamp,
		setMovePath: func(unit *Object, target types.Pointf) bool {
			return monsterCreatureSetMovePath50D5A0(unit, target, monsterMovePathHooks50D5A0{
				frame:        s.Frame,
				trace:        s.MapTraceRay,
				findWaypoint: findWaypoint,
				setPathStatus: func(status monsterWaypointPathStatus547F70) {
					s.waypointPathStatus547F70 = status
				},
				setDetailedPath: setDetailedPath,
				actuallyMove: func(unit *Object) bool {
					return monsterCreatureActuallyMove50D3B0(unit, s.MapTraceRay)
				},
			})
		},
		pathReset: func() bool {
			status := s.waypointPathStatus547F70
			s.waypointPathStatus547F70 = monsterWaypointPathOK547F70
			return status != monsterWaypointPathOK547F70
		},
		moveAudio: s.monsterMoveAudio534030,
		push:      unit.MonsterPushAction,
		pop:       unit.MonsterPopAction,
	}
}

func (s *Server) MonsterActionMoveTo5443F0(unit *Object, findWaypoint func(*Object, *types.Pointf) *Waypoint, setDetailedPath func(*Object, *types.Pointf)) bool {
	if unit == nil {
		return false
	}
	return monsterActionMoveTo5443F0(unit, s.monsterActionMoveToHooks5443F0(unit, findWaypoint, setDetailedPath))
}

// MonsterActionMoveToHome544950 binds the ACTION_MOVE_TO_HOME update wrapper
// to native-width server state. Its start, end, and cancel callbacks reuse the
// run-state helpers at 00534750 and 00534780.
func (s *Server) MonsterActionMoveToHome544950(unit *Object, findWaypoint func(*Object, *types.Pointf) *Waypoint, setDetailedPath func(*Object, *types.Pointf)) bool {
	if unit == nil {
		return false
	}
	return monsterActionMoveToHome544950(unit, s.monsterActionMoveToHooks5443F0(unit, findWaypoint, setDetailedPath))
}
