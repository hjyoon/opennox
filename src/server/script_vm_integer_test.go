package server

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicIntegerArithmeticThroughBothOpcodeFamilies(t *testing.T) {
	for _, tc := range []struct {
		name         string
		stack, store asm.Op
		left, right  uint32
		want         uint32
	}{
		{"wrapping add", asm.OpIntAdd, asm.OpStoreIntAdd, 0x7fffffff, 1, 0x80000000},
		{"signed subtraction", asm.OpIntSub, asm.OpStoreIntSub, 8, 11, 0xfffffffd},
		{"wrapping multiply", asm.OpIntMul, asm.OpStoreIntMul, 0x40000000, 3, 0xc0000000},
		{"signed quotient", asm.OpIntDiv, asm.OpStoreIntDiv, 0xfffffff9, 3, 0xfffffffe},
		{"signed remainder", asm.OpIntMod, asm.OpStoreIntMod, 0xfffffff9, 3, 0xffffffff},
		{"negative shift count", asm.OpIntLSh, asm.OpStoreIntLSh, 1, 0xffffffff, 0x80000000},
		{"arithmetic right shift", asm.OpIntRSh, asm.OpStoreIntRSh, 0x80000000, 36, 0xf8000000},
		{"bitwise and", asm.OpIntAnd, asm.OpStoreIntAnd, 0x55aa55aa, 0xf0f0f0f0, 0x50a050a0},
		{"bitwise or", asm.OpIntOr, asm.OpStoreIntOr, 0x55aa55aa, 0xf0f0f0f0, 0xf5faf5fa},
		{"bitwise xor", asm.OpIntXOr, asm.OpStoreIntXOr, 0x55aa55aa, 0xf0f0f0f0, 0xa55aa55a},
		// The Go backend already returns these words on signed division overflow.
		// GAME.EXE 00507695 and 005076D1 execute IDIV and raise a divide error.
		{"Go overflowing quotient", asm.OpIntDiv, asm.OpStoreIntDiv, 0x80000000, 0xffffffff, 0x80000000},
		{"Go overflowing remainder", asm.OpIntMod, asm.OpStoreIntMod, 0x80000000, 0xffffffff, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stack := scriptCallbackFunc502490("stack", 1,
				uint32(asm.OpPushInt), tc.left,
				uint32(asm.OpPushInt), tc.right,
				uint32(tc.stack), uint32(asm.OpReturn),
			)
			store := scriptCallbackFunc502490("store", 1,
				uint32(asm.OpPushInt), 0,
				uint32(asm.OpPushInt), 0,
				uint32(asm.OpPushInt), tc.right,
				uint32(tc.store), uint32(asm.OpReturn),
			)
			store.Values = []uint32{tc.left}
			vm := new(NoxScriptVM)
			vm.vm.funcs = []ScriptFunc{stack, store}
			if got, err := vm.CallFuncInd(0, nil); err != nil || got != tc.want {
				t.Fatalf("stack result = %08x, error %v, want %08x", got, err, tc.want)
			}
			if got, err := vm.CallFuncInd(1, nil); err != nil || got != tc.want || store.Values[0] != tc.want {
				t.Fatalf("assignment result = %08x, stored = %08x, error %v, want %08x", got, store.Values[0], err, tc.want)
			}
		})
	}
}
