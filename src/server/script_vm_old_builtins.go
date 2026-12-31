package server

import "github.com/opennox/noxscript/ns/asm"

// GAME.EXE 00508B70, PE32 file offset 0x108B70.
func (s *NoxScriptVM) callQualifiedBuiltin_508B70(function *ScriptFunc, builtinIndex asm.Builtin) error {
	if builtinIndex < 0 || builtinIndex > asm.BuiltinGetScore {
		if s.panicCompilerCheck(builtinIndex) {
			return nil
		}
	}
	// The original takes the unqualified route at 00508C16 when +0x24 is empty.
	if function.NamePref != "" {
		if classicBuiltinUsesNameSuffix_508C30(builtinIndex) {
			s.vm.nameSuffix = function.NamePref
		}
		if classicBuiltinUsesMapOffset_508C70(builtinIndex) {
			s.vm.dpos = function.PosOff
			s.vm.builtinDispatchWord = uint32(function.PosOff.X)
		} else {
			s.vm.builtinDispatchWord = 0x005C3408 // End of the five-entry offset table.
		}
	}
	err := s.CallBuiltinNative(builtinIndex)
	s.ResetBuiltin()
	return err
}

// classicBuiltinUsesNameSuffix_508C30 matches the six builtin targets
// shared by the name table at 005C33DC and the dispatch table at 005C308C.
func classicBuiltinUsesNameSuffix_508C30(builtin asm.Builtin) bool {
	switch builtin {
	case asm.BuiltinWall, asm.BuiltinObject, asm.BuiltinWaypoint,
		asm.BuiltinObjectGroup, asm.BuiltinWaypointGroup, asm.BuiltinWallGroup:
		return true
	default:
		return false
	}
}

// BuiltinOffsetTableScanWord_508C92 returns ECX at builtin entry. Music
// commands and missing-object predicates consume it even without a name suffix.
func (s *NoxScriptVM) BuiltinOffsetTableScanWord_508C92() uint32 {
	return s.vm.builtinDispatchWord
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
