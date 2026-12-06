package server

import (
	"bytes"
	"testing"

	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicScriptStringSlots512E40(t *testing.T) {
	var vm NoxScriptVM
	for slot := range uint32(1023) {
		if got := vm.NewString("duplicate\x00unread"); got != slot {
			t.Fatalf("registered slot = %d, want %d", got, slot)
		}
	}
	if got := vm.GetString(0); got != "duplicate" {
		t.Fatalf("first slot = %q", got)
	}
	if got := vm.NewString("last"); got != 1023 {
		t.Fatalf("last slot = %d, want 1023", got)
	}
	vm.PushString("overflow")
	if slot := vm.PopU32(); slot != 1023 || vm.GetString(slot) != "last" {
		t.Fatalf("full table returned slot %d with %q", slot, vm.GetString(slot))
	}
	if _, ok := vm.LookupString(1024); ok {
		t.Fatal("overflow added a new slot")
	}

	vm.Reset()
	if got := vm.NewString("\x00ignored"); got != 0 {
		t.Fatalf("first slot after reset = %d, want 0", got)
	}
	if value, ok := vm.LookupString(0); !ok || value != "" {
		t.Fatalf("empty string lookup = %q, %v", value, ok)
	}
}

func TestClassicScriptStringRegistrationKeepsLoadedSlots(t *testing.T) {
	var raw bytes.Buffer
	raw.WriteString("SCRIPT03STRG")
	scriptCallbackWriteInt502490(&raw, 1025)
	for range 1024 {
		scriptCallbackWriteString502490(&raw, "script literal")
	}
	scriptCallbackWriteString502490(&raw, "last map string\x00unread")
	raw.WriteString("CODE")
	scriptCallbackWriteInt502490(&raw, 0)
	raw.WriteString("DONE")

	var vm NoxScriptVM
	if err := vm.ReadScript(&raw); err != nil {
		t.Fatal(err)
	}
	if slot := vm.NewString("runtime"); slot != 1024 || vm.GetString(slot) != "last map string" {
		t.Fatalf("full table returned slot %d with %q", slot, vm.GetString(slot))
	}
}

func TestClassicScriptStringOperands512E40(t *testing.T) {
	var vm NoxScriptVM
	left := vm.NewString("same\x00left")
	right := vm.NewString("same\x00right")
	highByte := vm.NewString("\xff")
	lowByte := vm.NewString("\x7f")
	for _, tc := range []struct {
		op             asm.Op
		equal, greater uint32
	}{
		{asm.OpStringEq, 1, 0},
		{asm.OpStringLt, 0, 0},
		{asm.OpStringGt, 0, 1},
		{asm.OpStringLte, 1, 0},
		{asm.OpStringGte, 1, 1},
		{asm.OpStringNeq, 0, 1},
	} {
		t.Run(tc.op.String(), func(t *testing.T) {
			for _, operands := range []struct{ left, right, expected uint32 }{
				{left, right, tc.equal},
				{highByte, lowByte, tc.greater},
			} {
				vm.vm.funcs = []ScriptFunc{scriptCallbackFunc502490("compare", 1,
					uint32(asm.OpPushString), operands.left, uint32(asm.OpPushString), operands.right,
					uint32(tc.op), uint32(asm.OpReturn))}
				if err := vm.CallByIndex(0, nil, nil); err != nil {
					t.Fatal(err)
				}
				if got := vm.PopU32(); got != operands.expected {
					t.Fatalf("comparison = %d, want %d", got, operands.expected)
				}
			}
		})
	}

	vm.vm.funcs = []ScriptFunc{scriptCallbackFunc502490("append", 1,
		uint32(asm.OpPushString), left, uint32(asm.OpPushString), highByte,
		uint32(asm.OpStringAdd), uint32(asm.OpReturn))}
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := vm.PopString(); got != "same\xff" {
		t.Fatalf("concatenation = %q, want %q", got, "same\xff")
	}

	appendToVariable := scriptCallbackFunc502490("append to variable", 1,
		uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushString), highByte,
		uint32(asm.OpStoreStringAdd), uint32(asm.OpReturn))
	appendToVariable.Vars = []asm.VarDef{{Size: 1}}
	appendToVariable.VarsSz = 1
	appendToVariable.Values = []uint32{left}
	vm.vm.funcs = []ScriptFunc{appendToVariable}
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if slot := vm.PopU32(); vm.GetString(slot) != "same\xff" || appendToVariable.Values[0] != slot {
		t.Fatalf("compound result = slot %d with %q, stored slot %d", slot, vm.GetString(slot), appendToVariable.Values[0])
	}
}
