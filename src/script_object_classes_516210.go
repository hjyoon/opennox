package opennox

import (
	"slices"
	"strings"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server/noxscript"
)

// hasScriptObjectClass_516210 reads the class names at 005C0E74 in bit order.
// GAME.EXE PE32 file offset 0x116210.
func hasScriptObjectClass_516210(vm noxscript.VM) int {
	script := vm.(*noxScript)
	nameSlot := script.PopU32()
	unit := script.PopObject()
	if unit == nil {
		script.PushBool(false)
		return 0
	}
	name, _, _ := strings.Cut(script.GetString(nameSlot), "\x00")
	if bit := slices.Index(object.ClassNames, name); bit >= 0 {
		script.PushBool(unit.Class().Has(object.Class(1) << bit))
	}
	// Con08a and Wiz07C use names outside the table. GAME.EXE returns
	// without pushing a word when it reaches the table's null pointer.
	return 0
}

// hasScriptObjectSubclass_5162D0 checks the ordered rows at 005C0EF8.
// GAME.EXE PE32 file offset 0x1162D0.
func hasScriptObjectSubclass_5162D0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	nameSlot := script.PopU32()
	unit := script.PopObject()
	if unit == nil {
		script.PushBool(false)
		return 0
	}
	name, _, _ := strings.Cut(script.GetString(nameSlot), "\x00")
	for _, row := range object.SubClassNames {
		if bit := slices.Index(row, name); bit >= 0 {
			script.PushBool(unit.SubClass().Has(object.SubClass(1) << bit))
			return 0
		}
	}
	// The Go port bounds the lookup to the nine named rows.
	script.PushBool(false)
	return 0
}
