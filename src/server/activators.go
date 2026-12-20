package server

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type serverActivators struct {
	lastTimerID_5C4BC4 uint32
	firstTimer_833958  *scriptTimer
}

// GAME.EXE 0051AD40 allocates a 32-byte PE32 record. The Go record
// keeps saved IDs and resolved object references in distinct fields.
type scriptTimer struct {
	deadlineFrame        uint32 // PE32 +0x00.
	timerID              uint32 // PE32 +0x0C.
	savedTriggerScriptID uint32 // PE32 +0x10 before object binding.
	savedCallerScriptID  uint32 // PE32 +0x14 before object binding.
	args                 ActivatorArgs
	nextTimer            *scriptTimer // PE32 +0x18.
	previousTimer        *scriptTimer // PE32 +0x1C.
	detached             bool         // A running callback may cancel the next timer.
}

type ActivatorArgs struct {
	Callback int     // PE32 +0x04, script function index.
	Arg      uint32  // PE32 +0x08, optional argument to the callback.
	Trigger  *Object // PE32 +0x10 after object binding.
	Caller   *Object // PE32 +0x14 after object binding.
}

const scriptTimerSaveVersion_51AEA0 = 1

type scriptTimerWriter interface {
	WriteU16(uint16) error
	WriteU32(uint32) error
}

// GAME.EXE 0051AD20, PE32 file offset 0x11AD20.
func nextScriptTimerID_51AD20(lastTimerID uint32) uint32 {
	nextTimerID := lastTimerID + 1
	if nextTimerID > 32000 {
		return 1
	}
	return nextTimerID
}

func (s *serverActivators) appendTimers(first *scriptTimer) {
	if first == nil {
		return
	}
	if s.firstTimer_833958 == nil {
		s.firstTimer_833958 = first
		return
	}
	lastTimer := s.firstTimer_833958
	for lastTimer.nextTimer != nil {
		lastTimer = lastTimer.nextTimer
	}
	lastTimer.nextTimer = first
	first.previousTimer = lastTimer
}

// GAME.EXE 0051AD90, PE32 file offset 0x11AD90.
func (s *serverActivators) unlinkTimer_51AD90(timer *scriptTimer) *scriptTimer {
	next := timer.nextTimer
	if next != nil {
		next.previousTimer = timer.previousTimer
	}
	if previous := timer.previousTimer; previous != nil {
		previous.nextTimer = next
	} else {
		s.firstTimer_833958 = next
	}
	// A saved dispatch cursor can pass this entry after a callback removes it.
	*timer = scriptTimer{nextTimer: next, detached: true}
	return next
}

// Cancel removes the first timer with this ID. GAME.EXE 0051AD60,
// PE32 file offset 0x11AD60.
func (s *serverActivators) Cancel(timerID uint32) bool {
	for timer := s.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		if timer.timerID == timerID {
			s.unlinkTimer_51AD90(timer)
			return true
		}
	}
	return false
}

// CancelAll clears the active list and preserves the timer ID counter.
// GAME.EXE 0051AC60, PE32 file offset 0x11AC60.
func (s *serverActivators) CancelAll() {
	for timer := s.firstTimer_833958; timer != nil; {
		timer = s.unlinkTimer_51AD90(timer)
	}
}

// ClearOnObject cancels timers triggered by a removed object and clears
// its references as caller. GAME.EXE 0051AE60, PE32 file offset 0x11AE60.
func (s *serverActivators) ClearOnObject(removedObject *Object) {
	for timer := s.firstTimer_833958; timer != nil; {
		if timer.args.Trigger == removedObject {
			timer = s.unlinkTimer_51AD90(timer)
			continue
		}
		if timer.args.Caller == removedObject {
			timer.args.Caller = nil
		}
		timer = timer.nextTimer
	}
}

// ResolveObjs binds the saved script IDs once the objects exist.
// GAME.EXE 0051B0C0, PE32 file offset 0x11B0C0.
func (s *serverActivators) ResolveObjs(resolve func(id int) *Object) {
	for timer := s.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		if timer.savedTriggerScriptID != 0 {
			timer.args.Trigger = resolve(int(int32(timer.savedTriggerScriptID)))
			timer.savedTriggerScriptID = 0
		}
		if timer.savedCallerScriptID != 0 {
			timer.args.Caller = resolve(int(int32(timer.savedCallerScriptID)))
			timer.savedCallerScriptID = 0
		}
	}
}

func scriptTimerObjectID(object *Object, savedScriptID uint32) uint32 {
	if object != nil {
		return uint32(object.ScriptIDVal)
	}
	return savedScriptID
}

// GAME.EXE 0051AEA0, PE32 file offset 0x11AEA0.
func (s *serverActivators) writeTimers_51AEA0(currentFrame func() uint32, writer scriptTimerWriter) error {
	if err := writer.WriteU16(scriptTimerSaveVersion_51AEA0); err != nil {
		return err
	}
	if err := writer.WriteU32(currentFrame()); err != nil {
		return err
	}
	var timerCount uint32
	for timer := s.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		timerCount++
	}
	if err := writer.WriteU32(timerCount); err != nil {
		return err
	}
	for timer := s.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		// The original reads each field at its own transfer. It resolves
		// the trigger after the argument, and the caller after the trigger.
		if err := writer.WriteU32(timer.deadlineFrame); err != nil {
			return err
		}
		if err := writer.WriteU32(uint32(timer.args.Callback)); err != nil {
			return err
		}
		if err := writer.WriteU32(timer.args.Arg); err != nil {
			return err
		}
		if err := writer.WriteU32(scriptTimerObjectID(timer.args.Trigger, timer.savedTriggerScriptID)); err != nil {
			return err
		}
		if err := writer.WriteU32(scriptTimerObjectID(timer.args.Caller, timer.savedCallerScriptID)); err != nil {
			return err
		}
	}
	return nil
}

func readScriptDataItem(cf *cryptfile.CryptFile, item []byte) error {
	count, err := cf.Read(item)
	if err != nil {
		return err
	}
	if count != len(item) {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func readScriptDataWord(cf *cryptfile.CryptFile) (uint32, error) {
	var word [4]byte
	if err := readScriptDataItem(cf, word[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(word[:]), nil
}

// GAME.EXE 0051AF80, PE32 file offset 0x11AF80.
func (s *serverActivators) readTimers_51AF80(currentFrame func() uint32, cf *cryptfile.CryptFile) error {
	version, err := cf.ReadU16()
	if err != nil {
		return err
	}
	if version != scriptTimerSaveVersion_51AEA0 {
		return fmt.Errorf("unsupported activators version: %d", version)
	}
	savedFrame, err := readScriptDataWord(cf)
	if err != nil {
		return err
	}
	timerCount, err := readScriptDataWord(cf)
	if err != nil {
		return err
	}
	// Stage the restored queue and IDs until every record has been read.
	lastTimerID := s.lastTimerID_5C4BC4
	var first, last *scriptTimer
	for i := uint32(0); i < timerCount; i++ {
		var savedDeadline, callbackIndex, argument, triggerScriptID, callerScriptID uint32
		for _, field := range [...]*uint32{&savedDeadline, &callbackIndex, &argument, &triggerScriptID, &callerScriptID} {
			word, err := readScriptDataWord(cf)
			if err != nil {
				return fmt.Errorf("read activator %d: %w", i, err)
			}
			*field = word
		}
		deadline := currentFrame() - savedFrame + savedDeadline // GAME.EXE 0051B02D reads the frame for each timer.
		lastTimerID = nextScriptTimerID_51AD20(lastTimerID)
		timer := &scriptTimer{
			deadlineFrame:        deadline,
			timerID:              lastTimerID,
			args:                 ActivatorArgs{Callback: int(int32(callbackIndex)), Arg: argument},
			savedTriggerScriptID: triggerScriptID,
			savedCallerScriptID:  callerScriptID,
			previousTimer:        last,
		}
		if last == nil {
			first = timer
		} else {
			last.nextTimer = timer
		}
		last = timer
	}
	s.appendTimers(first)
	s.lastTimerID_5C4BC4 = lastTimerID
	return nil
}

func (s *serverActivators) EachTriggered(frame uint32, run func(ActivatorArgs)) {
	s.runDueTimers_51ADF0(func() uint32 { return frame }, run)
}

// GAME.EXE 0051ADF0, PE32 file offset 0x11ADF0.
func (s *serverActivators) runDueTimers_51ADF0(currentFrame func() uint32, run func(ActivatorArgs)) {
	for timer := s.firstTimer_833958; timer != nil; {
		if timer.detached || timer.deadlineFrame > currentFrame() {
			timer = timer.nextTimer
			continue
		}
		args := timer.args
		timer = s.unlinkTimer_51AD90(timer)
		run(args)
	}
}

// NewTimer schedules a classic script callback in FIFO order.
// GAME.EXE 0051ACA0, PE32 file offset 0x11ACA0.
func (s *Server) NewTimer(delayFrames int, callback int, argument uint32) uint32 {
	deadlineFrame := s.Frame() + uint32(delayFrames)
	s.Activators.lastTimerID_5C4BC4 = nextScriptTimerID_51AD20(s.Activators.lastTimerID_5C4BC4)
	timer := &scriptTimer{
		deadlineFrame: deadlineFrame,
		timerID:       s.Activators.lastTimerID_5C4BC4,
		args:          ActivatorArgs{Callback: int(int32(callback)), Arg: argument},
	}
	s.Activators.appendTimers(timer)
	return timer.timerID
}

func (s *Server) SaveActivators(cf *cryptfile.CryptFile) error {
	return s.Activators.writeTimers_51AEA0(s.Frame, cf)
}

func (s *Server) LoadActivators(cf *cryptfile.CryptFile) error {
	return s.Activators.readTimers_51AF80(s.Frame, cf)
}
