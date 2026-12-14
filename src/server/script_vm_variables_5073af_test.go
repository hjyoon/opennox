package server

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicObjectVariableUsesItsOwnDeclaration(t *testing.T) {
	vm := new(NoxScriptVM)
	vm.vm.funcs = []ScriptFunc{
		{FuncDef: asm.FuncDef{
			VarsSz: 5,
			Vars:   []asm.VarDef{{}, {Size: 3}, {Size: 2, Offs: 3}},
		}},
		{FuncDef: asm.FuncDef{
			VarsSz: 4,
			Vars:   []asm.VarDef{{Size: 1}, {Size: 1, Offs: 1}, {Size: 1, Offs: 2}},
		}},
		scriptCallbackFunc502490("object variables", 1,
			uint32(asm.OpLoadVarInt), 0, 0xfffffffe,
			uint32(asm.OpLoadVarPtr), 0, 0xfffffffe,
			uint32(asm.OpPushInt), 1,
			uint32(asm.OpIndexPtr),
			uint32(asm.OpPushInt), 98,
			uint32(asm.OpStoreInt),
			uint32(asm.OpIntAdd),
			uint32(asm.OpReturn),
		),
	}
	objectWords := [5]uint32{10, 11, 12, 13, 14}
	trigger := &Object{ScriptVars: unsafe.Pointer(&objectWords[0])}
	if err := vm.CallByIndex(2, nil, trigger); err != nil {
		t.Fatal(err)
	}
	if got := vm.PopU32(); got != 111 {
		t.Errorf("script result = %d, want object word 13 plus stored word 98", got)
	}
	if want := [5]uint32{10, 11, 12, 13, 98}; objectWords != want {
		t.Errorf("object words = %v, want %v", objectWords, want)
	}
}

func TestClassicArrayEndUsesTheOpcodeBoundAndReturnsToCaller(t *testing.T) {
	for _, test := range []struct {
		name string
		op   asm.Op
		want uint32
	}{
		{"integer exits at the end index", asm.OpIndexInt, 20},
		{"float admits the end index", asm.OpIndexFloat, 201},
	} {
		t.Run(test.name, func(t *testing.T) {
			vm := new(NoxScriptVM)
			vm.vm.funcs = []ScriptFunc{
				{},
				{
					FuncDef: asm.FuncDef{Vars: []asm.VarDef{{Size: 3}}},
					Values:  []uint32{10, 11, 12, 19},
				},
				scriptCallbackFunc502490("caller", 1,
					uint32(asm.OpCallScript), 3,
					uint32(asm.OpPushInt), 1,
					uint32(asm.OpIntAdd),
					uint32(asm.OpReturn),
				),
				scriptCallbackFunc502490("index", 1,
					uint32(asm.OpLoadVarPtr), 1, 0,
					uint32(asm.OpPushInt), 3,
					uint32(test.op),
					uint32(asm.OpPushInt), 200,
					uint32(asm.OpReturn),
				),
			}
			got, err := vm.CallFuncInd(2, nil)
			if err != nil || got != test.want || vm.OperandStackDepth() != 0 {
				t.Fatalf("call returned %d at depth %d, error %v, want %d at depth zero", got, vm.OperandStackDepth(), err, test.want)
			}
		})
	}
}

func TestClassicArrayReferencePreservesTheRawGlobalSelector(t *testing.T) {
	const globalSelector = 0x87654321
	vm := new(NoxScriptVM)
	vm.vm.funcs = []ScriptFunc{
		{},
		{FuncDef: asm.FuncDef{Vars: []asm.VarDef{{Size: 3}}}},
		scriptCallbackFunc502490("index reference", 0,
			uint32(asm.OpLoadVarPtr), globalSelector, 0,
			uint32(asm.OpPushInt), 2,
			uint32(asm.OpIndexPtr),
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpReturn0),
		),
	}
	called := false
	vm.CallBuiltinNative = func(asm.Builtin) error {
		called = true
		if want := []uint32{globalSelector, 2}; !slices.Equal(vm.vm.operandWords_979740, want) {
			t.Errorf("variable reference = %08X, want %08X", vm.vm.operandWords_979740, want)
		}
		return nil
	}
	if err := vm.CallByIndex(2, nil, nil); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("reference did not reach the builtin")
	}
}

func TestClassicCompoundAssignmentKeepsPE32ResultWord(t *testing.T) {
	for _, test := range []struct {
		name  string
		op    asm.Op
		left  uint32
		right uint32
		want  uint32
	}{
		{"shift count uses the low five bits", asm.OpStoreIntLSh, 1, 0xffffffff, 0x80000000},
		{"NaN preserves the larger payload", asm.OpStoreFloatAdd, 0x7fc10000, 0xff820000, 0xffc20000},
		{"NaN ties prefer a positive sign", asm.OpStoreFloatMul, 0xffc20000, 0x7fc20000, 0x7fc20000},
		{"invalid division has the x87 indefinite word", asm.OpStoreFloatDiv, 0, 0x80000000, 0xffc00000},
	} {
		t.Run(test.name, func(t *testing.T) {
			vm := new(NoxScriptVM)
			function := scriptCallbackFunc502490("assignment", 1,
				uint32(asm.OpPushInt), 0,
				uint32(asm.OpPushInt), 0,
				uint32(asm.OpPushInt), test.right,
				uint32(test.op),
				uint32(asm.OpReturn),
			)
			function.Values = []uint32{test.left}
			vm.vm.funcs = []ScriptFunc{function}
			got, err := vm.CallFuncInd(0, nil)
			if err != nil || got != test.want || function.Values[0] != test.want {
				t.Errorf("return = %08X, stored = %08X, error %v, want %08X", got, function.Values[0], err, test.want)
			}
		})
	}
}

func TestClassicFloatAssignmentPushesOriginalWord(t *testing.T) {
	const signalingNaN = 0x7f812345
	for _, tc := range []struct {
		name         string
		selector     uint32
		offset       uint32
		localStored  uint32
		globalStored uint32
		objectStored uint32
	}{
		{"local x87 store", 0, 0, 0x7fc12345, 0, 0},
		{"global x87 store", 1, 0, 0, 0x7fc12345, 0},
		{"object DWORD store", 0, 0xffffffff, 0, 0, signalingNaN},
		{"missing local word", 0, 1, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vm := new(NoxScriptVM)
			function := scriptCallbackFunc502490("float assignment", 1,
				uint32(asm.OpPushInt), tc.selector,
				uint32(asm.OpPushInt), tc.offset,
				uint32(asm.OpPushInt), signalingNaN,
				uint32(asm.OpStoreFloat),
				uint32(asm.OpReturn),
			)
			function.Values = make([]uint32, 1)
			vm.vm.funcs = []ScriptFunc{
				{FuncDef: asm.FuncDef{VarsSz: 2}},
				{Values: make([]uint32, 1)},
				function,
			}
			objectWords := [2]uint32{}
			trigger := &Object{ScriptVars: unsafe.Pointer(&objectWords[0])}
			if err := vm.CallByIndex(2, nil, trigger); err != nil {
				t.Fatal(err)
			}
			if got := vm.PopU32(); got != signalingNaN {
				t.Fatalf("assignment result = %08x, want raw %08x", got, signalingNaN)
			}
			if local, global, stored := function.Values[0], vm.vm.funcs[1].Values[0], objectWords[1]; local != tc.localStored ||
				global != tc.globalStored || stored != tc.objectStored {
				t.Fatalf("local, global, object = %08x, %08x, %08x, want %08x, %08x, %08x",
					local, global, stored, tc.localStored, tc.globalStored, tc.objectStored)
			}
		})
	}
}
