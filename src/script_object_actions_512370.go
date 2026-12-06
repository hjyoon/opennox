package opennox

import (
	"iter"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	ns4 "github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// scriptGroupExtentMembers reads the direct item list at GAME.EXE 0051252A,
// 0051419C and 005144E3. Every item supplies a live object extent lookup.
func (s *noxScript) scriptGroupExtentMembers(group *server.MapGroup) iter.Seq[*server.Object] {
	return func(yield func(*server.Object) bool) {
		for item := group.First(); item != nil; item = item.Next() {
			if member := s.s.ObjectByExtent4ED020(item.IndexOrWallXWord); member != nil && !yield(member) {
				return
			}
		}
	}
}

// moveScriptObjectToWaypoint_512370 checks the actor before resolving the
// waypoint. GAME.EXE PE32 file offset 0x112370.
func moveScriptObjectToWaypoint_512370(vm noxscript.VM) int {
	script := vm.(*noxScript)
	waypointIndex := int(script.PopI32())
	unit := script.PopObject()
	if unit == nil || unit.Flags().Has(object.FlagDead) {
		return 0
	}
	if waypoint := script.s.WPs.ByInd(waypointIndex); waypoint != nil {
		legacy.Nox_server_scriptMoveTo_5123C0(unit, waypoint)
	}
	return 0
}

// moveScriptGroupToWaypoint_512500 resolves a group and waypoint, then moves
// each object whose extent occurs in that group's item list. PE32 0x112500.
func moveScriptGroupToWaypoint_512500(vm noxscript.VM) int {
	script := vm.(*noxScript)
	waypointIndex := int(script.PopI32())
	group := script.PopGroup()
	waypoint := script.s.WPs.ByInd(waypointIndex)
	if waypoint == nil {
		return 0
	}
	for unit := range script.scriptGroupExtentMembers(group) {
		legacy.Nox_server_scriptMoveTo_5123C0(unit, waypoint)
	}
	return 0
}

// lookScriptGroupInDirection_512610 examines each direct extent as a possible
// living monster. GAME.EXE PE32 file offset 0x112610.
func lookScriptGroupInDirection_512610(vm noxscript.VM) int {
	script := vm.(*noxScript)
	direction := ns4.Direction(script.PopI32())
	group := script.PopGroup()
	for unit := range script.scriptGroupExtentMembers(group) {
		asObjectS(unit).LookAtDirection(direction)
	}
	return 0
}

// wanderScriptObjectGroup_512990 visits the raw group using the callback at
// 00512930. GAME.EXE PE32 file offset 0x112990.
func wanderScriptObjectGroup_512990(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupObjects_502670(script.PopGroup(), legacy.Nox_xxx_scriptMonsterRoam_512930)
}

// walkDestinationWithMapOffset_5140D7 adds the signed DWORD offsets under
// the gameplay x87 mode before storing each coordinate as binary32.
func (s *noxScript) walkDestinationWithMapOffset_5140D7(position types.Pointf) types.Pointf {
	offset := s.DPos()
	x := legacycrt.Add53TowardZero(float64(int32(offset.X)), float64(position.X))
	y := legacycrt.Add53TowardZero(float64(int32(offset.Y)), float64(position.Y))
	return types.Ptf(legacycrt.Float32TowardZero(x), legacycrt.Float32TowardZero(y))
}

// walkScriptObjectToPosition_5140B0 resolves the actor and applies its script
// position offset before dispatching to 00514110. PE32 0x1140B0.
func walkScriptObjectToPosition_5140B0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	position := script.PopPointf()
	if unit := script.PopObject(); unit != nil {
		destination := script.walkDestinationWithMapOffset_5140D7(position)
		legacy.Nox_xxx_monsterWalkTo_514110(unit, destination.X, destination.Y)
	}
	return 0
}

// walkScriptGroupToPosition_514170 passes each direct extent to 00514110
// with the destination computed from the current offset words. PE32 0x114170.
func walkScriptGroupToPosition_514170(vm noxscript.VM) int {
	script := vm.(*noxScript)
	position := script.PopPointf()
	group := script.PopGroup()
	for unit := range script.scriptGroupExtentMembers(group) {
		destination := script.walkDestinationWithMapOffset_5140D7(position)
		legacy.Nox_xxx_monsterWalkTo_514110(unit, destination.X, destination.Y)
	}
	return 0
}

// huntScriptObjectGroup_5157D0 visits the raw group using the callback at
// 005157A0. GAME.EXE PE32 file offset 0x1157D0.
func huntScriptObjectGroup_5157D0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupObjects_502670(script.PopGroup(), legacy.Nox_xxx_unitHunt_5157A0)
}

// idleScriptObjectGroup_515850 visits the raw group using the callback at
// 00515820. GAME.EXE PE32 file offset 0x115850.
func idleScriptObjectGroup_515850(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupObjects_502670(script.PopGroup(), legacy.Nox_xxx_unitIdle_515820)
}

// followScriptObject_515880 resolves the actor before looking up the leader.
// GAME.EXE PE32 file offset 0x115880.
func followScriptObject_515880(vm noxscript.VM) int {
	script := vm.(*noxScript)
	leaderHandle := int(script.PopI32())
	if unit := script.PopObject(); unit != nil {
		if leader := script.ScriptToObject(leaderHandle); leader != nil {
			legacy.Nox_xxx_unitSetFollow_5158C0(unit, leader)
		}
	}
	return 0
}

// followScriptObjectGroup_515910 resolves the leader before traversing the
// group through 005158C0. GAME.EXE PE32 file offset 0x115910.
func followScriptObjectGroup_515910(vm noxscript.VM) int {
	script := vm.(*noxScript)
	leaderHandle := int(script.PopI32())
	groupIndex := int(script.PopI32())
	leader := script.ScriptToObject(leaderHandle)
	if leader == nil {
		return 0
	}
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	return script.visitScriptGroupObjects_502670(group, func(unit *server.Object) {
		legacy.Nox_xxx_unitSetFollow_5158C0(unit, leader)
	})
}

// attackScriptObject_515CF0 resolves the actor, then forwards its resolved
// target to 00515D30. GAME.EXE PE32 file offset 0x115CF0.
func attackScriptObject_515CF0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	if unit := script.PopObject(); unit != nil {
		legacy.Nox_xxx_mobSetFightTarg_515D30(unit, script.ScriptToObject(targetHandle))
	}
	return 0
}

// attackScriptObjectGroup_515DB0 passes the resolved target, including zero,
// to the callback at 00515D30. GAME.EXE PE32 file offset 0x115DB0.
func attackScriptObjectGroup_515DB0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	groupIndex := int(script.PopI32())
	target := script.ScriptToObject(targetHandle)
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	return script.visitScriptGroupObjects_502670(group, func(unit *server.Object) {
		legacy.Nox_xxx_mobSetFightTarg_515D30(unit, target)
	})
}
