package noxscript

import "github.com/opennox/noxscript/ns/asm"

func init() {
	Register(asm.BuiltinObjectGroup, lookupObjectGroupHandle_514940)
}

// lookupObjectGroupHandle_514940 resolves a qualified map group of object kind.
// GAME.EXE PE32 file offset 0x114940.
func lookupObjectGroupHandle_514940(vm VM) int {
	groupName := popQualifiedScriptName(vm)
	vm.PushHandleNS(vm.NoxScript().ObjectGroup(groupName))
	return 0
}
