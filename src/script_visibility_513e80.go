package opennox

import (
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// isScriptObjectVisible_513E80 consumes the target handle first and resolves
// the observer first. GAME.EXE PE32 file offset 0x113E80.
func isScriptObjectVisible_513E80(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	observer := script.PopObject()
	target := script.ScriptToObject(targetHandle)
	visible := observer != nil && target != nil &&
		withinScriptVisibilityRange_513EAB(observer.Pos(), target.Pos()) &&
		script.s.CanInteract(observer, target, 0)
	script.PushBool(visible)
	return 0
}

// withinScriptVisibilityRange_513EAB compares each retained x87 delta with
// the binary32 limit at 00583CD4. FCOMP admits equality and unordered values.
// GAME.EXE PE32 file offsets 0x113EAB and 0x183CD4.
func withinScriptVisibilityRange_513EAB(observer, target types.Pointf) bool {
	const scriptVisibilityAxisLimit_583CD4 = 512.0
	dx := legacycrt.Add53TowardZero(float64(observer.X), -float64(target.X))
	if math.Abs(dx) > scriptVisibilityAxisLimit_583CD4 {
		return false
	}
	dy := legacycrt.Add53TowardZero(float64(observer.Y), -float64(target.Y))
	return !(math.Abs(dy) > scriptVisibilityAxisLimit_583CD4)
}
