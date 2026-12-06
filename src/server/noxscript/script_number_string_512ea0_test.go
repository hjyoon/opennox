package noxscript

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"
)

type scriptNumberStringVM struct {
	VM
	word   uint32
	result string
}

func (vm *scriptNumberStringVM) PopI32() int32           { return int32(vm.word) }
func (vm *scriptNumberStringVM) PopU32() uint32          { return vm.word }
func (vm *scriptNumberStringVM) PushString(value string) { vm.result = value }

func TestClassicScriptNumberStrings512EA0(t *testing.T) {
	for _, tc := range []struct {
		builtin asm.Builtin
		word    uint32
		want    string
	}{
		{asm.BuiltinIntToString, 0x80000000, "-2147483648"},
		{asm.BuiltinIntToString, 0x7fffffff, "2147483647"},
		{asm.BuiltinFloatToString, 0x3fa00000, "1.250000"},
		{asm.BuiltinFloatToString, 0x3c000000, "0.007813"},
		{asm.BuiltinFloatToString, 0xbc000000, "-0.007813"},
		{asm.BuiltinFloatToString, 0x80000000, "0.000000"},
		{asm.BuiltinFloatToString, 0x80000001, "-0.000000"},
		{asm.BuiltinFloatToString, 0x5f800000, "18446744073709552000.000000"},
		{asm.BuiltinFloatToString, 0x7f7fffff, "340282346638528860000000000000000000000.000000"},
		{asm.BuiltinFloatToString, 0x7f800000, "1.#INF00"},
		{asm.BuiltinFloatToString, 0xff800000, "-1.#INF00"},
		{asm.BuiltinFloatToString, 0x7f812345, "1.#QNAN0"},
		{asm.BuiltinFloatToString, 0xffc00000, "-1.#IND00"},
	} {
		vm := scriptNumberStringVM{word: tc.word}
		status, registered := CallBuiltin(&vm, tc.builtin)
		if !registered || status != 0 || vm.result != tc.want {
			t.Errorf("builtin %d(%#08x) = %q, status %d, registered %v, want %q",
				tc.builtin, tc.word, vm.result, status, registered, tc.want)
		}
	}
}
