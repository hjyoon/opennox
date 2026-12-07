package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server/noxscript"
)

const (
	scriptGameBallTypeOffset_81B170 = 0x81B170 - 0x5D4594
	scriptCrownTypeOffset_81B174    = 0x81B174 - 0x5D4594
)

// isScriptGameBall_516D70 uses the classic builtin's GameBall type cache.
// GAME.EXE PE32 file offset 0x116D70.
func isScriptGameBall_516D70(vm noxscript.VM) int {
	return pushScriptObjectiveTypeMatch(vm.(*noxScript), scriptGameBallTypeOffset_81B170, "GameBall")
}

// isScriptCrown_516DC0 uses the classic builtin's Crown type cache.
// GAME.EXE PE32 file offset 0x116DC0.
func isScriptCrown_516DC0(vm noxscript.VM) int {
	return pushScriptObjectiveTypeMatch(vm.(*noxScript), scriptCrownTypeOffset_81B174, "Crown")
}

func pushScriptObjectiveTypeMatch(script *noxScript, cacheOffset uintptr, typeName string) int {
	unit := script.PopObject()
	if unit == nil {
		// Both original handlers return without pushing a word on a lookup miss.
		return 0
	}
	typeIndex := memmap.PtrUint32(0x5D4594, cacheOffset)
	if *typeIndex == 0 {
		*typeIndex = uint32(script.s.Types.IndByID(typeName))
	}
	script.PushBool(uint32(unit.TypeInd) == *typeIndex)
	return 0
}
