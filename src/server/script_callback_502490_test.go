package server

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/opennox/libs/script"
	"github.com/opennox/noxscript/ns/asm"
)

func scriptCallbackWriteInt502490(buf *bytes.Buffer, value int32) {
	var raw [4]byte
	binary.LittleEndian.PutUint32(raw[:], uint32(value))
	buf.Write(raw[:])
}

func scriptCallbackWriteString502490(buf *bytes.Buffer, value string) {
	scriptCallbackWriteInt502490(buf, int32(len(value)))
	buf.WriteString(value)
}

func scriptCallbackFunc502490(name string, returns int, code ...uint32) ScriptFunc {
	return ScriptFunc{FuncDef: asm.FuncDef{
		Name:   name,
		Return: returns,
		Code:   code,
	}}
}

func TestScriptCallbackRaw502490PreservesGatesAndOneShotFlag(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("callback", 0, uint32(asm.OpReturn0)),
	}

	for _, tc := range []struct {
		name      string
		block     ScriptCallback
		wantNil   bool
		wantFlags uint32
	}{
		{
			name:      "disabled",
			block:     ScriptCallback{Flags: 0xa5a50001, Func: 0},
			wantNil:   true,
			wantFlags: 0xa5a50001,
		},
		{
			name:      "missing function",
			block:     ScriptCallback{Flags: 0xa5a50000, Func: -1},
			wantNil:   true,
			wantFlags: 0xa5a50000,
		},
		{
			name:      "one shot",
			block:     ScriptCallback{Flags: 0xa5a50002, Func: 0},
			wantFlags: 0xa5a50003,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := uint32(0x89abcdef)
			got := s.RunScriptCallback_502490(&tc.block, nil, nil, &out)
			if (got == nil) != tc.wantNil {
				t.Fatalf("result = %p, want nil=%v", got, tc.wantNil)
			}
			if !tc.wantNil && got != &out {
				t.Fatalf("result = %p, want output pointer %p", got, &out)
			}
			if out != 0 {
				t.Fatalf("output = %#08x, want zero", out)
			}
			if tc.block.Flags != tc.wantFlags {
				t.Fatalf("flags = %#08x, want %#08x", tc.block.Flags, tc.wantFlags)
			}
		})
	}
}

func TestScriptCallbackRaw502490ReloadsLiveReturnMetadata(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	block := ScriptCallback{Func: 0}
	const value = uint32(0x89abcdef)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490(
			"mutating callback",
			1,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpPushInt), value,
			uint32(asm.OpReturn),
		),
		scriptCallbackFunc502490("live descriptor", 0, uint32(asm.OpReturn0)),
	}
	called := false
	s.CallBuiltinNative = func(asm.Builtin) error {
		called = true
		block.Func = 1
		return nil
	}

	out := uint32(0xfedcba98)
	if got := s.RunScriptCallback_502490(&block, nil, nil, &out); got != &out {
		t.Fatalf("result = %p, want output pointer %p", got, &out)
	}
	if !called {
		t.Fatal("initial callback was not executed")
	}
	if block.Func != 1 {
		t.Fatalf("live function = %d, want 1", block.Func)
	}
	if out != 0 {
		t.Fatalf("output = %#08x, want zero from live non-returning descriptor", out)
	}
	if s.OperandStackDepth() != 0 {
		t.Fatalf("stack length = %d, want zero", s.OperandStackDepth())
	}
}

func TestScriptCallbackRaw502490RestoresLoadedStringBoundary(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	s.vm.scriptStringTable_97BB40 = make([]string, 2, 4)
	copy(s.vm.scriptStringTable_97BB40, []string{"loaded zero", "loaded one"})
	s.vm.loadedStringCount_75AE1C = len(s.vm.scriptStringTable_97BB40)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490(
			"string callback",
			0,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpReturn0),
		),
	}
	s.CallBuiltinNative = func(asm.Builtin) error {
		if got := s.NewString("temporary zero"); got != 2 {
			t.Fatalf("first temporary string index = %d, want 2", got)
		}
		if got := s.NewString("temporary one"); got != 3 {
			t.Fatalf("second temporary string index = %d, want 3", got)
		}
		return nil
	}

	out := uint32(0x89abcdef)
	block := ScriptCallback{Func: 0}
	s.RunScriptCallback_502490(&block, nil, nil, &out)
	if want := []string{"loaded zero", "loaded one"}; !reflect.DeepEqual(s.vm.scriptStringTable_97BB40, want) {
		t.Fatalf("strings = %q, want %q", s.vm.scriptStringTable_97BB40, want)
	}
	backing := s.vm.scriptStringTable_97BB40[:cap(s.vm.scriptStringTable_97BB40)]
	if backing[2] != "" || backing[3] != "" {
		t.Fatalf("released backing strings = %q, want empty", backing[2:])
	}
	if got := s.NewString("reused"); got != 2 {
		t.Fatalf("reused temporary string index = %d, want 2", got)
	}
}

func TestReadScript502490RecordsAndResetsLoadedStringBoundary(t *testing.T) {
	var raw bytes.Buffer
	raw.WriteString("SCRIPT03")
	raw.WriteString("STRG")
	scriptCallbackWriteInt502490(&raw, 2)
	scriptCallbackWriteString502490(&raw, "loaded zero")
	scriptCallbackWriteString502490(&raw, "loaded one\x00trailing bytes")
	raw.WriteString("CODE")
	scriptCallbackWriteInt502490(&raw, 0)
	raw.WriteString("DONE")

	s := new(NoxScriptVM)
	s.Init(nil)
	if err := s.ReadScript(bytes.NewReader(raw.Bytes())); err != nil {
		t.Fatalf("ReadScript: %v", err)
	}
	if s.vm.loadedStringCount_75AE1C != 2 {
		t.Fatalf("loaded string boundary = %d, want 2", s.vm.loadedStringCount_75AE1C)
	}
	if got := s.NewString("temporary"); got != 2 {
		t.Fatalf("temporary string index = %d, want 2", got)
	}
	s.resetCallbackStrings_502513()
	if want := []string{"loaded zero", "loaded one"}; !reflect.DeepEqual(s.vm.scriptStringTable_97BB40, want) {
		t.Fatalf("strings = %q, want %q", s.vm.scriptStringTable_97BB40, want)
	}

	s.Reset()
	if s.vm.loadedStringCount_75AE1C != 0 || len(s.vm.scriptStringTable_97BB40) != 0 {
		t.Fatalf("boundary/strings after reset = %d/%q, want 0/empty", s.vm.loadedStringCount_75AE1C, s.vm.scriptStringTable_97BB40)
	}
}

func TestScriptCallbackQueue502490KeepsOriginalCapacity(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	blocks := make([]ScriptCallback, noxScriptCallbackQueueCap+1)
	callers := make([]Object, len(blocks))
	triggers := make([]Object, len(blocks))
	for i := range blocks {
		s.queueScriptCallback_5025A0(&blocks[i], &callers[i], &triggers[i])
	}
	if got := len(s.vm.callbacks); got != noxScriptCallbackQueueCap {
		t.Fatalf("callback queue length = %d, want %d", got, noxScriptCallbackQueueCap)
	}
	for i, got := range s.vm.callbacks {
		if got.Block != &blocks[i] || got.Caller != &callers[i] || got.Trigger != &triggers[i] {
			t.Fatalf("callback %d = {%p %p %p}, want {%p %p %p}", i, got.Block, got.Caller, got.Trigger, &blocks[i], &callers[i], &triggers[i])
		}
	}
}

func TestScriptCallbackRaw502490QueuesWhileStackIsBusy(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490(
			"must be deferred",
			0,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpReturn0),
		),
	}
	executed := false
	s.CallBuiltinNative = func(asm.Builtin) error {
		executed = true
		return nil
	}
	s.PushU32(0x89abcdef)
	block := ScriptCallback{Flags: 0xa5a50002, Func: 0}
	caller := new(Object)
	trigger := new(Object)
	out := uint32(0xfedcba98)

	if got := s.RunScriptCallback_502490(&block, caller, trigger, &out); got != &out {
		t.Fatalf("result = %p, want output pointer %p", got, &out)
	}
	if executed {
		t.Fatal("busy callback executed instead of being queued")
	}
	if block.Flags != 0xa5a50003 {
		t.Fatalf("flags = %#08x, want one-shot bit set", block.Flags)
	}
	if out != 0 {
		t.Fatalf("output = %#08x, want zero", out)
	}
	if want := []uint32{0x89abcdef}; !reflect.DeepEqual(s.vm.operandWords_979740, want) {
		t.Fatalf("stack = %#v, want %#v", s.vm.operandWords_979740, want)
	}
	if len(s.vm.callbacks) != 1 {
		t.Fatalf("callback queue length = %d, want 1", len(s.vm.callbacks))
	}
	queued := s.vm.callbacks[0]
	if queued.Block != &block || queued.Caller != caller || queued.Trigger != trigger {
		t.Fatalf("queued callback = {%p %p %p}, want {%p %p %p}", queued.Block, queued.Caller, queued.Trigger, &block, caller, trigger)
	}
}

func TestScriptCallbackRaw502490DrainsFirstDeferredCallback(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490(
			"outer",
			1,
			uint32(asm.OpPushInt), 17,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpReturn),
		),
		scriptCallbackFunc502490(
			"deferred",
			1,
			uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall),
			uint32(asm.OpPushInt), 42,
			uint32(asm.OpReturn),
		),
	}
	outerCaller := new(Object)
	deferredCaller := new(Object)
	deferredTrigger := new(Object)
	outer := ScriptCallback{Func: 0}
	deferred := ScriptCallback{Func: 1}
	out := uint32(0x89abcdef)
	var events []string
	s.CallBuiltinNative = func(asm.Builtin) error {
		switch s.Caller() {
		case outerCaller:
			events = append(events, "outer")
			s.NewString("temporary")
			if got := s.RunScriptCallback_502490(&deferred, deferredCaller, deferredTrigger, &out); got != &out || out != 0 {
				t.Fatalf("admitting a deferred script returned %p and %d, want %p and zero", got, out, &out)
			}
		case deferredCaller:
			events = append(events, "deferred")
			if s.Trigger() != deferredTrigger || s.OperandStackDepth() != 0 || len(s.vm.scriptStringTable_97BB40) != 0 {
				t.Fatal("deferred script did not receive its own trigger and cleared VM state")
			}
		default:
			t.Fatalf("unexpected caller %p", s.Caller())
		}
		return nil
	}
	if got := s.RunScriptCallback_502490(&outer, outerCaller, nil, &out); got != &out {
		t.Fatalf("result = %p, want shared result word %p", got, &out)
	}
	if want := []string{"outer", "deferred"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if len(s.vm.callbacks) != 0 {
		t.Fatalf("callback queue length = %d, want zero", len(s.vm.callbacks))
	}
	if out != 42 {
		t.Fatalf("output = %d, want deferred callback's 42", out)
	}
}

func TestScriptCallbackRaw502490DisabledHeadStopsDrain(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("outer", 1, uint32(asm.OpPushInt), 17, uint32(asm.OpReturn)),
	}
	outer := ScriptCallback{Func: 0}
	oneShot := ScriptCallback{Flags: scriptCallbackOneShot, Func: 0}
	next := ScriptCallback{Func: 0}
	out := uint32(0)

	s.PushU32(1)
	s.RunScriptCallback_502490(&oneShot, nil, nil, &out)
	s.RunScriptCallback_502490(&next, nil, nil, &out)
	s.PopU32()
	got := s.RunScriptCallback_502490(&outer, nil, nil, &out)

	if got != &out || out != 0 {
		t.Fatalf("result = %p with value %d, want %p with zero", got, out, &out)
	}
	if len(s.vm.callbacks) != 2 || s.vm.callbacks[0].Block != &oneShot || s.vm.callbacks[1].Block != &next {
		t.Fatal("the disabled one-shot head must leave both entries queued")
	}
}

func TestScriptEventUsesLiveTableAfterHandler_4F9012(t *testing.T) {
	s := new(NoxScriptVM)
	s.Init(nil)
	handler := []uint32{uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall), uint32(asm.OpReturn0)}
	s.vm.funcs = []ScriptFunc{
		scriptCallbackFunc502490("PlayerDeath initial", 0, handler...),
		scriptCallbackFunc502490("OtherEvent", 0, handler...),
	}
	var calls int
	s.CallBuiltinNative = func(asm.Builtin) error {
		calls++
		if calls == 1 {
			s.vm.funcs = []ScriptFunc{
				scriptCallbackFunc502490("OtherEvent", 0, handler...),
				scriptCallbackFunc502490("PlayerDeath replacement", 0, handler...),
				scriptCallbackFunc502490("PlayerDeath appended", 0, handler...),
			}
		}
		return nil
	}

	s.OnEvent(script.EventPlayerDeath)
	if calls != 3 {
		t.Fatalf("PlayerDeath calls = %d, want initial, replacement and appended handlers", calls)
	}
}
