package server

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"
)

func runClassicFloatOpcode(t *testing.T, op asm.Op, leftWord, rightWord uint32) (result, stored uint32) {
	t.Helper()
	var code []uint32
	switch op {
	case asm.OpPushFloat:
		code = []uint32{uint32(op), leftWord}
	case asm.OpFloatNeg:
		code = []uint32{uint32(asm.OpPushInt), leftWord, uint32(op)}
	case asm.OpStoreFloatAdd, asm.OpStoreFloatSub, asm.OpStoreFloatMul, asm.OpStoreFloatDiv:
		code = []uint32{uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), rightWord, uint32(op)}
	default:
		code = []uint32{uint32(asm.OpPushInt), leftWord, uint32(asm.OpPushInt), rightWord, uint32(op)}
	}
	code = append(code, uint32(asm.OpReturn))
	function := scriptCallbackFunc502490("float operation", 1, code...)
	function.Values = []uint32{leftWord}
	var vm NoxScriptVM
	vm.vm.funcs = []ScriptFunc{function}
	result, err := vm.CallFuncInd(0, nil)
	if err != nil || vm.OperandStackDepth() != 0 {
		t.Fatalf("%s left operand depth %d with error %v", op, vm.OperandStackDepth(), err)
	}
	return result, function.Values[0]
}

func TestClassicFloatArithmetic50758DMatchesGameplayWords(t *testing.T) {
	for _, tc := range []struct {
		op             asm.Op
		left, right    uint32
		result, stored uint32
	}{
		{asm.OpPushFloat, 0x7f812345, 0, 0x7fc12345, 0x7f812345},
		{asm.OpFloatNeg, 0x7f812345, 0, 0xffc12345, 0x7f812345},
		{asm.OpFloatAdd, 0x3f800000, 0x33800001, 0x3f800000, 0x3f800000},
		{asm.OpFloatSub, 0x3f800000, 0x33800001, 0x3f7ffffe, 0x3f800000},
		{asm.OpFloatMul, 0x7f7fffff, 0x40000000, 0x7f7fffff, 0x7f7fffff},
		{asm.OpFloatDiv, 0x3f800000, 0xc0400000, 0xbeaaaaaa, 0x3f800000},
		{asm.OpFloatDiv, 0, 0x80000000, 0xffc00000, 0},
		{asm.OpStoreFloatAdd, 0x3f800000, 0x33800001, 0x3f800000, 0x3f800000},
		{asm.OpStoreFloatSub, 0x3f800000, 0x33800001, 0x3f7ffffe, 0x3f7ffffe},
		{asm.OpStoreFloatMul, 0x80000001, 0x3f000001, 0x80000000, 0x80000000},
		{asm.OpStoreFloatDiv, 0x3f800000, 0xc0400000, 0xbeaaaaaa, 0xbeaaaaaa},
	} {
		result, stored := runClassicFloatOpcode(t, tc.op, tc.left, tc.right)
		if result != tc.result || stored != tc.stored {
			t.Errorf("%s(%#08x, %#08x) returned %#08x and stored %#08x, want %#08x/%#08x", tc.op,
				tc.left, tc.right, result, stored, tc.result, tc.stored)
		}
	}
}

func TestClassicFloatComparison5082ACMatchesX87Flags(t *testing.T) {
	for _, tc := range []struct {
		op                              asm.Op
		unordered, less, equal, greater uint32
	}{
		{asm.OpFloatEq, 1, 0, 1, 0},
		{asm.OpFloatLt, 1, 1, 0, 0},
		{asm.OpFloatGt, 0, 0, 0, 1},
		{asm.OpFloatLte, 1, 1, 1, 0},
		{asm.OpFloatGte, 0, 0, 1, 1},
		{asm.OpFloatNeq, 0, 1, 0, 1},
	} {
		for _, pair := range []struct{ left, right, want uint32 }{
			{0x7f812345, 0x3f800000, tc.unordered},
			{0x3f800000, 0xffc12345, tc.unordered},
			{0x3f800000, 0x40000000, tc.less},
			{0x80000000, 0, tc.equal},
			{0x40000000, 0x3f800000, tc.greater},
		} {
			result, _ := runClassicFloatOpcode(t, tc.op, pair.left, pair.right)
			if result != pair.want {
				t.Errorf("%s(%#08x, %#08x) returned %d, want %d", tc.op, pair.left, pair.right, result, pair.want)
			}
		}
	}
}
