package opennox

import (
	"errors"
	"fmt"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// GAME.EXE 00542904 through 0054292C recognize the builtins whose last operand is a function index.
func hasTrailingBuiltinCallbackOperand_542904(builtin asm.Builtin) bool {
	switch builtin {
	case asm.BuiltinSecondTimer, asm.BuiltinFrameTimer, asm.BuiltinSecondTimerWithArg,
		asm.BuiltinFrameTimerWithArg, asm.BuiltinSetCallback, asm.BuiltinSetDialog:
		return true
	default:
		return false
	}
}

// GAME.EXE 0054297F selects SetDialog for relocation of its opening callback as well.
func hasDialogStartCallbackOperand_54297F(builtin asm.Builtin) bool {
	return builtin == asm.BuiltinSetDialog
}

var errStopScript = errors.New("noxscript: exit")

func (s *noxScript) callBuiltinNative(fi asm.Builtin) error {
	res, ok := noxscript.CallBuiltin(s, fi)
	if !ok {
		res, ok = s.PanicScriptCall(fi)
	}
	if !ok {
		res, ok = legacy.CallScriptBuiltin(fi)
	}
	if !ok {
		if fi < 0 || int(fi) >= len(noxScriptBuiltins) {
			return fmt.Errorf("noxscript: invalid builtin index: %d (%x)", fi, fi)
		}
		res = noxScriptBuiltins[fi](s)
	}
	if res != 0 {
		if fi == asm.BuiltinStopScript {
			return errStopScript
		}
		return fmt.Errorf("noxscript: builtin %v failed", fi)
	}
	return nil
}

var noxScriptBuiltins = [asm.BuiltinGetScore + 1]noxscript.Builtin{
	asm.BuiltinSecondTimer:        nsSecondTimer_512320,
	asm.BuiltinFrameTimer:         nsFrameTimer_512350,
	asm.BuiltinSecondTimerWithArg: nsSecondTimerWithArg_512DE0,
	asm.BuiltinFrameTimerWithArg:  nsFrameTimerWithArg_512E10,
	asm.BuiltinCancelTimer:        nsCancelTimer_5141F0,
	asm.BuiltinSetRoamFlag:        nsSetRoamFlag515C40,
	asm.BuiltinGroupSetRoamFlag:   nsGroupSetRoamFlag515CB0,
}

// GAME.EXE PE32 file offset 0x112320. The seconds word is multiplied by
// the tick rate at 0085B3FC with a 32-bit result.
func nsSecondTimer_512320(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	delaySeconds := int(s.PopI32())
	delayFrames := int(s.s.SecToFrames(delaySeconds))
	s.PushU32(s.s.NewTimer(delayFrames, callback, 0))
	return 0
}

// GAME.EXE PE32 file offset 0x112350.
func nsFrameTimer_512350(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	delayFrames := int(s.PopI32())
	s.PushU32(s.s.NewTimer(delayFrames, callback, 0))
	return 0
}

// GAME.EXE PE32 file offset 0x112DE0.
func nsSecondTimerWithArg_512DE0(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	argument := s.PopU32()
	delaySeconds := int(s.PopI32())
	delayFrames := int(s.s.SecToFrames(delaySeconds))
	s.PushU32(s.s.NewTimer(delayFrames, callback, argument))
	return 0
}

// GAME.EXE PE32 file offset 0x112E10.
func nsFrameTimerWithArg_512E10(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	argument := s.PopU32()
	delayFrames := int(s.PopI32())
	s.PushU32(s.s.NewTimer(delayFrames, callback, argument))
	return 0
}

// GAME.EXE PE32 file offset 0x1141F0.
func nsCancelTimer_5141F0(vm noxscript.VM) int {
	s := vm.(*noxScript)
	timerID := s.PopU32()
	s.PushBool(s.s.Activators.Cancel(timerID))
	return 0
}
