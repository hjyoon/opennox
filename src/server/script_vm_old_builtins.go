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
	if s.builtinNeedsDPos(builtinIndex) {
		s.vm.dpos = function.PosOff
	}
	err := s.CallBuiltinNative(builtinIndex)
	s.ResetBuiltin()
	return err
}

func (s *NoxScriptVM) builtinNeedsDPos(fi asm.Builtin) bool {
	// TODO: 7 items in the array, but the count is set to 5; why?
	var check = []asm.Builtin{
		asm.BuiltinWall,
		asm.BuiltinMoveObject, asm.BuiltinMoveWaypoint,
		asm.BuiltinPushObject,
		asm.BuiltinWalk, asm.BuiltinGroupWalk,
		asm.BuiltinEffect,
	}
	for _, ind := range check[:5] {
		if fi == ind {
			return true
		}
	}
	return false
}
