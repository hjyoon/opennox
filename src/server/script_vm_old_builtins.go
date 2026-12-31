package server

import "github.com/opennox/noxscript/ns/asm"

// GAME.EXE 00508B70, PE32 file offset 0x108B70.
func (s *NoxScriptVM) callQualifiedBuiltin_508B70(function *ScriptFunc, builtinIndex asm.Builtin) error {
	if builtinIndex < 0 || builtinIndex > asm.BuiltinGetScore {
		if s.panicCompilerCheck(builtinIndex) {
			return nil
		}
	}
	s.vm.nameSuffix = function.NamePref
	// The original takes the unqualified route at 00508C16 when +0x24 is empty.
	if function.NamePref != "" && classicBuiltinUsesMapOffset_508C70(builtinIndex) {
		s.vm.dpos = function.PosOff
	}
	err := s.CallBuiltinNative(builtinIndex)
	s.ResetBuiltin()
	return err
}

// classicBuiltinUsesMapOffset_508C70 checks the five entries selected by the
// count word at 005C33F0. GAME.EXE PE32 file offset 0x108C70.
func classicBuiltinUsesMapOffset_508C70(builtin asm.Builtin) bool {
	switch builtin {
	case asm.BuiltinWall, asm.BuiltinMoveObject, asm.BuiltinMoveWaypoint,
		asm.BuiltinPushObject, asm.BuiltinWalk:
		return true
	default:
		return false
	}
}
