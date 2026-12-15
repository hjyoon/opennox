package server

import (
	"strings"

	"github.com/opennox/libs/script"
	"github.com/opennox/opennox/v1/internal/noxscriptqueue"
)

// GAME.EXE 005025A0 queues three PE32 pointers in records of 12 bytes.
type noxScriptCallback struct {
	Block   *ScriptCallback // PE32 +0x00, first entry at 0075AC00.
	Caller  *Object         // PE32 +0x04, first entry at 0075AC04.
	Trigger *Object         // PE32 +0x08, first entry at 0075AC08.
}

const (
	noxScriptCallbackQueueCap = noxscriptqueue.Capacity
	scriptCallbackDisabled    = 0x1 // GAME.EXE 005024A0 skips a disabled callback.
	scriptCallbackOneShot     = 0x2 // GAME.EXE 005024B4 disables the callback before running it.
)

// RunScriptCallback_502490 executes or queues one NoxScript callback.
// The original DWORD result lives at 0075ABF8.
func (s *NoxScriptVM) RunScriptCallback_502490(callback *ScriptCallback, caller, trigger *Object, resultWord *uint32) *uint32 {
	*resultWord = 0
	flags := callback.Flags
	if flags&scriptCallbackDisabled != 0 {
		return nil
	}
	functionIndex := int(callback.Func)
	if cb, ok := s.virtual.funcs[functionIndex]; ok && cb.Fnc != nil {
		s.vm.caller = caller
		s.vm.trigger = trigger
		if err := cb.Fnc(); err != nil {
			ScriptLog.Printf("ScriptCallback: %s: %v", cb.Name, err)
		}
		*resultWord = 0
		return resultWord
	}
	if functionIndex == -1 {
		return nil
	}
	if flags&scriptCallbackOneShot != 0 {
		callback.Flags |= scriptCallbackDisabled
	}
	if s.OperandStackDepth() != 0 {
		s.queueScriptCallback_5025A0(callback, caller, trigger)
		return resultWord
	}
	s.executeClassicCallback_5024DF(functionIndex, callback, caller, trigger, resultWord)
	return resultWord
}

// executeClassicCallback_5024DF runs one entry and completes the original
// return-word, operand, string and queue operations in order.
func (s *NoxScriptVM) executeClassicCallback_5024DF(functionIndex int, callback *ScriptCallback, caller, trigger *Object, resultWord *uint32) {
	if err := s.CallByIndex(functionIndex, caller, trigger); err != nil {
		ScriptLog.Println(err)
	} else {
		functions := s.Funcs()
		functionIndex = int(callback.Func)
		if functionIndex >= 0 && functionIndex < len(functions) && functions[functionIndex].Return != 0 {
			*resultWord = s.PopU32()
		}
	}
	s.resetCallbackOperands_502520()
	s.resetCallbackStrings_502513()
	s.removeScriptCallback_5025E0(callback, caller, trigger)
	if len(s.vm.callbacks) > 0 {
		next := s.vm.callbacks[0]
		s.RunScriptCallback_502490(next.Block, next.Caller, next.Trigger, resultWord)
	}
}

func (s *NoxScriptVM) queueScriptCallback_5025A0(callback *ScriptCallback, caller, trigger *Object) {
	s.vm.callbacks = noxscriptqueue.Append(s.vm.callbacks, noxScriptCallback{
		Block: callback, Caller: caller, Trigger: trigger,
	})
}

// resetCallbackStrings_502513 releases the temporary suffix before queued
// callbacks run. GAME.EXE PE32 file offset 0x102513.
func (s *NoxScriptVM) resetCallbackStrings_502513() {
	firstTemporarySlot := min(s.vm.loadedStringCount_75AE1C, len(s.vm.scriptStringTable_97BB40))
	clear(s.vm.scriptStringTable_97BB40[firstTemporarySlot:])
	s.vm.scriptStringTable_97BB40 = s.vm.scriptStringTable_97BB40[:firstTemporarySlot]
}

func (s *NoxScriptVM) removeScriptCallback_5025E0(callback *ScriptCallback, caller, trigger *Object) {
	s.vm.callbacks = noxscriptqueue.Remove(s.vm.callbacks, noxScriptCallback{
		Block: callback, Caller: caller, Trigger: trigger,
	})
}

func (s *NoxScriptVM) OnEvent(event script.EventType) {
	prefix := string(event)
	for functionIndex := 0; ; functionIndex++ {
		// GAME.EXE 004F9012 and 004F9039 reload the table and count
		// after calling a PlayerDeath handler. Other map events do the same.
		functions := s.Funcs()
		if functionIndex >= len(functions) {
			return
		}
		if strings.HasPrefix(functions[functionIndex].Name(), prefix) {
			if err := s.CallByIndex(functionIndex, nil, nil); err != nil {
				ScriptLog.Println(err)
			}
		}
	}
}
