package noxscript

import (
	"strings"

	"github.com/opennox/noxscript/ns/asm"
)

var builtins = make(map[asm.Builtin]Builtin)

type Builtin func(s VM) int

func Register(op asm.Builtin, fnc Builtin) {
	if _, ok := builtins[op]; ok {
		panic("already registered")
	}
	builtins[op] = fnc
}

func CallBuiltin(vm VM, op asm.Builtin) (int, bool) {
	fnc, ok := builtins[op]
	if !ok {
		return 0, false
	}
	return fnc(vm), true
}

// popQualifiedScriptName appends the current map suffix as a C string, as at
// GAME.EXE 005134C9 for Object and 00514839 for Waypoint.
func popQualifiedScriptName(vm VM) string {
	name, _, _ := strings.Cut(vm.PopString(), "\x00")
	mapSuffix, _, _ := strings.Cut(vm.NameSuff(), "\x00")
	return name + mapSuffix
}
