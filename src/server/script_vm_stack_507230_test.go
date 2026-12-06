package server

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicScriptStackPreservesPE32CapacityAndEmptySlot(t *testing.T) {
	vm := new(NoxScriptVM)
	if got := vm.PopU32(); got != 0 {
		t.Fatalf("fresh empty stack = %08X, want zero", got)
	}
	for i := uint32(1); i <= 1024; i++ {
		vm.PushU32(i)
	}
	vm.PushI32(-11)
	vm.PushBool(true)
	vm.PushF32(1.5)
	vm.PushString("overflow")
	if got := vm.OperandStackDepth(); got != 1024 {
		t.Fatalf("full stack depth = %d, want 1024", got)
	}
	for want := uint32(1024); want != 0; want-- {
		if got := vm.PopU32(); got != want {
			t.Fatalf("operand = %08X, want %08X", got, want)
		}
	}
	if got := vm.PopI32(); got != 1 {
		t.Errorf("empty stack slot zero = %08X, want 1", got)
	}
	if got := vm.OperandStackDepth(); got != 0 {
		t.Errorf("empty pop changed the depth to %d", got)
	}
}

func TestDirectClassicScriptCallReturnsValueWithoutLeakingOperand(t *testing.T) {
	vm := new(NoxScriptVM)
	const (
		callerOperand = 0x10203040
		returnWord    = 0x89abcdef
	)
	vm.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("compute", 1, uint32(asm.OpPushInt), returnWord, uint32(asm.OpReturn)),
	}
	vm.PushU32(callerOperand)
	got, err := vm.CallFunc("compute", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != returnWord {
		t.Errorf("return = %08X, want %08X", got, uint32(returnWord))
	}
	if got := vm.OperandStackDepth(); got != 1 {
		t.Errorf("caller stack depth = %d, want 1", got)
	}
	if got := vm.PopU32(); got != callerOperand {
		t.Errorf("caller operand = %08X, want %08X", got, uint32(callerOperand))
	}
}

func TestClassicScriptReturnUsesLiveFunctionDescriptor(t *testing.T) {
	vm := new(NoxScriptVM)
	vm.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("old descriptor", 1,
			uint32(asm.OpPushInt), 32,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpReturn),
		),
	}
	vm.CallBuiltinNative = func(asm.Builtin) error {
		vm.vm.funcs = []ScriptFunc{scriptCallbackFunc502490("new descriptor", 0, uint32(asm.OpReturn0))}
		return nil
	}
	vm.PushU32(24)
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := vm.OperandStackDepth(); got != 1 {
		t.Errorf("caller stack depth = %d, want 1 after the replacement descriptor returns zero words", got)
	}
	if got := vm.PopU32(); got != 24 {
		t.Errorf("caller operand = %d, want 24", got)
	}
}

func TestClassicScriptStopUnwindsOnlyTheCallee(t *testing.T) {
	vm := new(NoxScriptVM)
	vm.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("caller", 1,
			uint32(asm.OpPushInt), 100,
			uint32(asm.OpCallScript), 1,
			uint32(asm.OpIntAdd), uint32(asm.OpReturn),
		),
		scriptCallbackFunc502490("callee", 1,
			uint32(asm.OpPushInt), 21,
			uint32(asm.OpPushInt), 35,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinStopScript),
			uint32(asm.OpPushInt), 255,
			uint32(asm.OpReturn),
		),
	}
	vm.CallBuiltinNative = func(builtinIndex asm.Builtin) error {
		if builtinIndex != asm.BuiltinStopScript {
			t.Fatalf("unexpected builtin %v", builtinIndex)
		}
		return ErrStopClassicScript
	}
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := vm.OperandStackDepth(); got != 1 {
		t.Fatalf("caller return stack depth = %d, want 1", got)
	}
	if got := vm.PopU32(); got != 135 {
		t.Errorf("caller return = %d, want 100 plus the callee's last operand (35)", got)
	}
}
