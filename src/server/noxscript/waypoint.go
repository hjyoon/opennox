package noxscript

import (
	"math"

	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func init() {
	Register(asm.BuiltinWaypoint, lookupWaypointHandle_514800)
	Register(asm.BuiltinGetWaypointX, scriptWaypointX_513570)
	Register(asm.BuiltinGetWaypointY, scriptWaypointY_5135F0)
	Register(asm.BuiltinIsWaypointOn, scriptIsWaypointOn_512CE0)
	Register(asm.BuiltinWaypointOn, scriptWaypointOn_5126D0)
	Register(asm.BuiltinWaypointOff, scriptWaypointOff_512790)
	Register(asm.BuiltinWaypointToggle, scriptWaypointToggle_512850)
	Register(asm.BuiltinMoveWaypoint, moveScriptWaypoint_513700)

	Register(asm.BuiltinWaypointGroup, lookupWaypointGroupHandle_5148A0)
	Register(asm.BuiltinWaypointGroupOn, scriptWaypointGroupOn_5126F0)
	Register(asm.BuiltinWaypointGroupOff, scriptWaypointGroupOff_5127B0)
	Register(asm.BuiltinWaypointGroupToggle, scriptWaypointGroupToggle_512870)
}

// lookupWaypointHandle_514800 resolves a qualified published waypoint.
// GAME.EXE PE32 file offset 0x114800.
func lookupWaypointHandle_514800(vm VM) int {
	waypointName := popQualifiedScriptName(vm)
	vm.PushHandleNS(vm.NoxScript().Waypoint(waypointName))
	return 0
}

// scriptWaypointX_513570 pushes the raw X word at PE32 waypoint offset +0x08.
// GAME.EXE PE32 file offset 0x113570.
func scriptWaypointX_513570(vm VM) int {
	var coordinateWord uint32
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		coordinateWord = math.Float32bits(waypoint.Pos().X)
	}
	vm.PushU32(coordinateWord)
	return 0
}

// scriptWaypointY_5135F0 pushes the raw Y word at PE32 waypoint offset +0x0C.
// GAME.EXE PE32 file offset 0x1135F0.
func scriptWaypointY_5135F0(vm VM) int {
	var coordinateWord uint32
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		coordinateWord = math.Float32bits(waypoint.Pos().Y)
	}
	vm.PushU32(coordinateWord)
	return 0
}

// scriptIsWaypointOn_512CE0 tests the enabled bit at PE32 +0x1E0.
// GAME.EXE PE32 file offset 0x112CE0.
func scriptIsWaypointOn_512CE0(vm VM) int {
	waypoint := vm.PopWaypointNS()
	vm.PushBool(waypoint != nil && waypoint.IsEnabled())
	return 0
}

// GAME.EXE PE32 file offset 0x1126D0.
func scriptWaypointOn_5126D0(vm VM) int {
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		waypoint.Enable(true)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112790.
func scriptWaypointOff_512790(vm VM) int {
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		waypoint.Enable(false)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112850.
func scriptWaypointToggle_512850(vm VM) int {
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		waypoint.Toggle()
	}
	return 0
}

// moveScriptWaypoint_513700 stores the script coordinates plus signed map
// offsets. GAME.EXE PE32 file offset 0x113700.
func moveScriptWaypoint_513700(vm VM) int {
	yWord := vm.PopU32()
	xWord := vm.PopU32()
	if waypoint := vm.PopWaypointNS(); waypoint != nil {
		mapOffset := vm.DPos()
		waypoint.SetPos(types.Pointf{
			X: scriptCoordinateWithMapOffset_513727(xWord, int32(mapOffset.X)),
			Y: scriptCoordinateWithMapOffset_513727(yWord, int32(mapOffset.Y)),
		})
	}
	return 0
}

// scriptCoordinateWithMapOffset_513727 loads the full signed offset and
// rounds toward zero under the gameplay x87 control word. The waypoint
// and object move sequences start at PE32 file offsets 0x113727 and 0x1136C7.
func scriptCoordinateWithMapOffset_513727(word uint32, mapOffset int32) float32 {
	if word&0x7fffffff > 0x7f800000 {
		return math.Float32frombits(word | 0x00400000)
	}
	coordinate := float64(math.Float32frombits(word))
	return legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(mapOffset), coordinate))
}

// lookupWaypointGroupHandle_5148A0 resolves a qualified map group of waypoint
// kind. GAME.EXE PE32 file offset 0x1148A0.
func lookupWaypointGroupHandle_5148A0(vm VM) int {
	groupName := popQualifiedScriptName(vm)
	vm.PushHandleNS(vm.NoxScript().WaypointGroup(groupName))
	return 0
}

// GAME.EXE PE32 file offset 0x1126F0. The leaf callback is 00512720.
func scriptWaypointGroupOn_5126F0(vm VM) int {
	if group := vm.PopWpGroupNS(); group != nil {
		group.Enable(true)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x1127B0. The leaf callback is 005127E0.
func scriptWaypointGroupOff_5127B0(vm VM) int {
	if group := vm.PopWpGroupNS(); group != nil {
		group.Enable(false)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112870. The leaf callback is 005128A0.
func scriptWaypointGroupToggle_512870(vm VM) int {
	if group := vm.PopWpGroupNS(); group != nil {
		group.Toggle()
	}
	return 0
}
