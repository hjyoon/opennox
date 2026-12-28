package input

import (
	"log/slog"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
)

const (
	keyboardScanCount      = 256
	keyboardEventBuf       = 256
	keyReleased       byte = 1
	keyPressed        byte = 2
)

// The PE32 event bank at 006948B0 uses an 8-byte stride at 00430727.
type noxKeyEventInt struct {
	code              keybind.Key // PE32 +0x00.
	state             byte        // PE32 +0x01, written at 0047FAE2.
	suppressed        bool        // PE32 +0x02, set for Alt+Tab or focus loss at 0043075D and 0043077C.
	reserved          byte        // PE32 +0x03, between the suppression byte and the sequence.
	eventSequence     uint32      // PE32 +0x04, stores the DirectInput sequence at 0047FAD2.
	freshPress        bool        // OpenNox tap tracking for gameplay shortcuts.
	imeConfirmRelease bool
}

// KeyboardEvent is a polled event valid during a KeyboardEvents iteration.
type KeyboardEvent struct {
	record   *noxKeyEventInt
	keyboard *keyboardHandler
}

func (ev KeyboardEvent) Key() keybind.Key { return ev.record.code }
func (ev KeyboardEvent) Pressed() bool    { return ev.record.state == keyPressed }

// IMEConfirmRelease reports the release of a Return owned by the text input method.
func (ev KeyboardEvent) IMEConfirmRelease() bool { return ev.record.imeConfirmRelease }

// SetHandled records the GUI result on both the event and the current key.
func (ev KeyboardEvent) SetHandled(handled bool) {
	ev.record.suppressed = handled
	ev.keyboard.SetFlagKey(ev.record.code, handled)
}

// The PE32 key table at 006950B0 stores the scan code at +0x00. Go uses it as the slot index.
type noxKeyState struct {
	state      byte   // PE32 +0x01, copied from the event at 00430792 and set by 004309D0.
	suppressed bool   // PE32 +0x02, copied at 0043079E.
	repeatTick uint32 // PE32 +0x04. GAME.EXE 00430990 reads this repeat timestamp.
}

type noxKeyEvent struct {
	Code              keybind.Key
	Pressed           bool
	Seq               uint
	imeConfirmRelease bool
}

func newKeyboardHandler(log *slog.Logger, sequenceSource Sequencer, focusLost bool) *keyboardHandler {
	h := &keyboardHandler{
		log:                log,
		sequenceSource:     sequenceSource,
		focusLost:          focusLost,
		keyboardEventQueue: make(chan noxKeyEvent, keyboardEventBuf),
	}
	h.resetKeyStates_430140()
	return h
}

type keyboardHandler struct {
	log                    *slog.Logger
	sequenceSource         Sequencer
	focusLost              bool // PE32 focus-loss word at 0068C74C.
	capsLock               bool // PE32 Caps Lock word at 006F7A40.
	imeBuffer              string
	imeReturnHeld          [keyboardScanCount]bool
	keyBinding             *keybind.Binding
	keyboardEventQueue     chan noxKeyEvent
	keyStateByCode_6950B0  [keyboardScanCount]noxKeyState
	polledKeyEvents_6948B0 [keyboardEventBuf]noxKeyEventInt
	onFullScreen           []func()
	onString               []func(str string)
	onKeyPress             []func(key keybind.Key)
}

func (h *keyboardHandler) OnToggleFullScreen(fnc func()) {
	h.onFullScreen = append(h.onFullScreen, fnc)
}

func (h *keyboardHandler) OnInputString(fnc func(str string)) {
	h.onString = append(h.onString, fnc)
}

func (h *keyboardHandler) OnKeyPress(fnc func(key keybind.Key)) {
	h.onKeyPress = append(h.onKeyPress, fnc)
}

func (h *keyboardHandler) resetKeyStates_430140() {
	clear(h.imeReturnHeld[:])
	for scan := range h.keyStateByCode_6950B0 {
		h.keyStateByCode_6950B0[scan] = noxKeyState{state: keyReleased}
	}
	for i := range h.polledKeyEvents_6948B0 {
		h.polledKeyEvents_6948B0[i].freshPress = false
	}
}

func (h *keyboardHandler) GetInputEditBuffer() string {
	return h.imeBuffer
}

func (h *keyboardHandler) setIMEBuffer(buf string) {
	h.imeBuffer = buf
}

func (h *keyboardHandler) GetKeyFlag(k keybind.Key) bool {
	return k < keyboardScanCount && h.keyStateByCode_6950B0[k].suppressed
}

func (h *keyboardHandler) IsPressed(key keybind.Key) bool {
	return key < keyboardScanCount && h.keyStateByCode_6950B0[key].state == keyPressed
}

func (h *keyboardHandler) IsReleased(key keybind.Key) bool {
	if key >= keyboardScanCount {
		return false
	}
	state := h.keyStateByCode_6950B0[key]
	return state.state == keyReleased || state.suppressed
}

func (h *keyboardHandler) SetFlagKey(k keybind.Key, v bool) {
	if k < keyboardScanCount {
		h.keyStateByCode_6950B0[k].suppressed = v
	}
}

// updateCapsLock_47FA1E uses the current state and suppression flag.
func (h *keyboardHandler) updateCapsLock_47FA1E() {
	state := &h.keyStateByCode_6950B0[keybind.KeyCaps]
	if state.suppressed {
		return
	}
	if state.state == keyPressed {
		h.capsLock = !h.capsLock
	}
	state.suppressed = true
}

func (h *keyboardHandler) KeyboardKeys() []keybind.Key {
	var out []keybind.Key
	for _, event := range h.polledKeyEvents_6948B0 {
		if event.code == 0 {
			break
		}
		out = append(out, event.code)
	}
	return out
}

func (h *keyboardHandler) KeyModCtrl() bool {
	return h.IsPressed(keybind.KeyLCtrl) || h.IsPressed(keybind.KeyRCtrl)
}

func (h *keyboardHandler) KeyModAlt() bool {
	return h.IsPressed(keybind.KeyLAlt) || h.IsPressed(keybind.KeyRAlt)
}

func (h *keyboardHandler) KeyModShift() bool {
	return h.IsPressed(keybind.KeyLShift) || h.IsPressed(keybind.KeyRShift)
}

func (h *keyboardHandler) Keyboard(ev *seat.KeyboardEvent) {
	if !h.focusLost && ev.Pressed && ev.Key == keybind.KeyEnter && h.KeyModAlt() {
		for _, fnc := range h.onFullScreen {
			fnc()
		}
		return
	}
	event := noxKeyEvent{Code: ev.Key, Pressed: ev.Pressed}
	// The composition may end before the GUI polls the queue. Carry ownership
	// through any repeat presses and mark the release so it still clears key state.
	switch ev.Key {
	case keybind.KeyEnter, keybind.KeyKpEnter:
		if ev.Pressed {
			if h.imeReturnHeld[ev.Key] || h.imeBuffer != "" {
				h.imeReturnHeld[ev.Key] = true
				return
			}
		} else {
			event.imeConfirmRelease = h.imeReturnHeld[ev.Key]
			h.imeReturnHeld[ev.Key] = false
		}
	case keybind.KeyBackspace, keybind.KeyDel:
		if ev.Pressed && h.imeBuffer != "" {
			return
		}
	}
	h.pushKeyEvent(event)
}

func (h *keyboardHandler) TextInput(ev *seat.TextInputEvent) {
	h.setIMEBuffer("")
	for _, fnc := range h.onString {
		fnc(ev.Text)
	}
}

func (h *keyboardHandler) TextEdit(ev *seat.TextEditEvent) {
	h.setIMEBuffer(ev.Text)
}

func (h *keyboardHandler) pushKeyEvent(e noxKeyEvent) {
	// GAME.EXE uses 0 to end the event bank and 0xff to retry the DirectInput read.
	// A seat supplies keyboard events with a scan code between those markers.
	if e.Code == 0 || e.Code >= keyboardScanCount-1 {
		return
	}
	e.Seq = h.sequenceSource.NextEventSeq()
	select {
	case h.keyboardEventQueue <- e:
	default:
		h.log.Warn("cannot keep up, keyboard event dropped")
	}
}

func (h *keyboardHandler) nextKeyEvent() *noxKeyEvent {
	select {
	case e, ok := <-h.keyboardEventQueue:
		if !ok {
			return nil
		}
		return &e
	default:
		return nil
	}
}

func (h *keyboardHandler) readQueuedKeyEvent_47FA80() (noxKeyEventInt, bool) {
	event := h.nextKeyEvent()
	if event == nil {
		return noxKeyEventInt{}, false
	}
	state := keyReleased
	if event.Pressed {
		state = keyPressed
	}
	return noxKeyEventInt{
		code:              event.Code,
		state:             state,
		eventSequence:     uint32(event.Seq),
		imeConfirmRelease: event.imeConfirmRelease,
	}, true
}

func (h *keyboardHandler) pollKeyEvents_430710(inputTick uint) bool {
	now := uint32(inputTick)
	end := 0
	for i := range h.polledKeyEvents_6948B0 {
		ev, ok := h.readQueuedKeyEvent_47FA80()
		h.polledKeyEvents_6948B0[i] = ev
		if !ok {
			break
		}
		end++
	}

	for i := range end {
		ev := &h.polledKeyEvents_6948B0[i]
		if ev.code == keybind.KeyCaps {
			// The original poll updates Caps Lock before replacing the previous key state.
			h.updateCapsLock_47FA1E()
		}
		ev.suppressed = h.focusLost || (ev.code == keybind.KeyTab && h.KeyModAlt())
		ev.freshPress = ev.state == keyPressed && !ev.suppressed && !h.IsPressed(ev.code)
		h.keyStateByCode_6950B0[ev.code] = noxKeyState{
			state:      ev.state,
			suppressed: ev.suppressed,
			repeatTick: now,
		}
	}
	hadInput := h.appendHeldKeyRepeat_4307D0(now, end) || end != 0
	// TODO: this probably needs a loop
	if ev := &h.polledKeyEvents_6948B0[0]; ev.code != 0 && !ev.suppressed && ev.state == keyPressed {
		for _, fnc := range h.onKeyPress {
			fnc(ev.code)
		}
	}
	return hadInput
}

func (h *keyboardHandler) appendHeldKeyRepeat_4307D0(now uint32, end int) bool {
	if h.focusLost || end == len(h.polledKeyEvents_6948B0) {
		return false
	}
	for scan := range h.keyStateByCode_6950B0 {
		state := &h.keyStateByCode_6950B0[scan]
		// GAME.EXE 00430817 requires more than 10 ticks since the repeat reference.
		if state.state != keyPressed || now-state.repeatTick <= 10 {
			continue
		}
		event := &h.polledKeyEvents_6948B0[end]
		event.code, event.state, event.suppressed = keybind.Key(scan), keyPressed, false
		event.freshPress = false
		event.imeConfirmRelease = false
		if end+1 < len(h.polledKeyEvents_6948B0) {
			h.polledKeyEvents_6948B0[end+1].code = 0
		}
		for i := range h.keyStateByCode_6950B0 {
			h.keyStateByCode_6950B0[i].repeatTick = now
		}
		state.repeatTick = now - 12
		return true
	}
	return false
}
