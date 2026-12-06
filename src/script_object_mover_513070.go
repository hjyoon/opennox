package opennox

import (
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// createScriptObjectMover_513070 returns the created mover's script ID.
// GAME.EXE PE32 file offset 0x113070.
func createScriptObjectMover_513070(vm noxscript.VM) int {
	script := vm.(*noxScript)
	speed := script.PopF32()
	waypointIndex := script.PopI32()
	target := script.PopObject()
	if target == nil {
		script.PushU32(0)
		return 0
	}
	speedUnits := server.X87TruncateSignedQwordLow_566DCC(float64(speed))
	mover := script.s.createScriptMover_5130E0(target, waypointIndex, speedUnits)
	script.PushI32(int32(mover.ScriptID()))
	return 0
}

// createScriptGroupMovers_513160 visits the raw object-group leaves in order.
// GAME.EXE PE32 file offset 0x113160.
func createScriptGroupMovers_513160(vm noxscript.VM) int {
	script := vm.(*noxScript)
	speed := script.PopF32()
	waypointIndex := script.PopI32()
	group := script.PopGroup()
	speedUnits := server.X87TruncateSignedQwordLow_566DCC(float64(speed))
	return script.visitScriptGroupObjects_502670(group, func(target *server.Object) {
		script.s.createScriptMover_5130E0(target, waypointIndex, speedUnits)
	})
}

// createScriptMover_5130E0 queues, initializes, and enables a mover.
// GAME.EXE PE32 file offset 0x1130E0. The initial waypoint is a raw map
// index, and the signed speed occupies the dword read by 0054F7FD.
func (s *Server) createScriptMover_5130E0(target *server.Object, waypointIndex, speedUnits int32) *server.Object {
	mover := s.NewObjectByTypeID("Mover")
	if mover == nil {
		return nil
	}
	s.CreateObjectAt(mover, nil, target.Pos())
	update := mover.UpdateDataMover()
	mover.SetMoverTargetFor(update, target)
	update.StartWaypointIndex = waypointIndex
	update.SpeedUnitsBits = math.Float32frombits(uint32(speedUnits))
	update.MovementState = 0
	mover.HorizontalVelocity = types.Pointf{}
	legacy.TurnObjectOn_4E75B0(mover)
	s.Objs.AddToUpdatable(mover)
	return mover
}
