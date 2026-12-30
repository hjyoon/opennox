package input

import (
	"image"
	"log/slog"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	noxlog "github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

type Sequencer interface {
	NextEventSeq() uint
}

var _ Sequencer = (*Handler)(nil)

type Handler struct {
	log *slog.Logger
	inp seat.Input
	m   *mouseHandler
	k   *keyboardHandler
	textHandler
	nextEventSequence            uint // Arrival sequence for queued events.
	inputTick_699148             uint // GAME.EXE 004308BB advances this after polling.
	lastInputActivityTick_69914C uint // GAME.EXE 004306FF and 004307C3 store the last activity tick.
	pendingKey                   bool
	onQuit                       []func()
}

// New creates a new input handler.
func New(log *slog.Logger, inp seat.Input, focusLost bool, lang int) *Handler {
	log = noxlog.WithSystem(log, "input")
	h := &Handler{log: log, inp: inp}
	h.m = newMouseHandler(log, focusLost)
	h.k = newKeyboardHandler(log, h, focusLost)
	if source, ok := inp.(interface{ CapsLockActive() bool }); ok {
		h.k.capsLock = source.CapsLockActive()
	}
	h.SetLanguage(lang)
	inp.OnInput(h.InputEvent)
	return h
}

// EnableMouseTiming records button events and their input queue delay.
func (h *Handler) EnableMouseTiming() {
	h.m.timing = true
	if source, ok := h.inp.(interface{ EnableMouseTiming() }); ok {
		source.EnableMouseTiming()
	}
}

// SetMouseTrace links mouse button edges to the optional diagnostics recorder.
func (h *Handler) SetMouseTrace(trace *inputtrace.Recorder) {
	h.m.trace = trace
	h.EnableMouseTiming()
	if source, ok := h.inp.(interface{ EnableNativeMouseTiming() }); ok {
		source.EnableNativeMouseTiming()
	}
}

// MouseEdgeID returns the current fresh, applied edge. A held button has no ID.
func (h *Handler) MouseEdgeID(btn seat.MouseButton) uint64 {
	if h.m.trace == nil {
		return 0
	}
	if i := toMouseBtn(btn); i >= 0 {
		return h.m.appliedEdge[i]
	}
	return 0
}

// NextEventSeq implements Sequencer.
func (h *Handler) NextEventSeq() uint {
	sequence := h.nextEventSequence
	h.nextEventSequence++
	return sequence
}

// CurrentSeq returns the current input tick.
func (h *Handler) CurrentSeq() uint {
	return h.inputTick_699148
}

func (h *Handler) SeqDelay() int {
	return int(h.inputTick_699148) - int(h.lastInputActivityTick_69914C)
}

// IdleTicks_4308DE subtracts the PE32 input clocks as unsigned DWORDs.
// GAME.EXE compares this result at file offset 0x0308EC.
func (h *Handler) IdleTicks_4308DE() uint32 {
	return uint32(h.inputTick_699148) - uint32(h.lastInputActivityTick_69914C)
}

// GetSensitivity returns current mouse sensitivity setting.
func (h *Handler) GetSensitivity() float32 {
	return h.m.GetSensitivity()
}

// SetSensitivity sets mouse sensitivity.
func (h *Handler) SetSensitivity(v float32) {
	h.m.SetSensitivity(v)
}

// GetMousePos returns current mouse position in canvas coordinates.
func (h *Handler) GetMousePos() image.Point {
	return h.m.GetMousePos()
}

// GetMouseRel returns relative mouse position in canvas coordinates.
func (h *Handler) GetMouseRel() image.Point {
	return h.m.GetMouseRel()
}

// ChangeMousePos changes mouse position either in absolute value or relatively.
func (h *Handler) ChangeMousePos(p image.Point, isAbs bool) {
	pos := h.m.ChangeMousePos(p, isAbs)
	if warper, ok := h.inp.(seat.MouseWarper); ok {
		warper.WarpMouse(pos)
	}
}

// SetMouseBounds changes mouse boundaries.
func (h *Handler) SetMouseBounds(rect image.Rectangle) {
	h.m.SetMouseBounds(rect)
}

// IsMousePressed check if mouse button is pressed.
func (h *Handler) IsMousePressed(btn seat.MouseButton) bool {
	return h.m.IsMousePressed(btn)
}

// GetMouseState return current mouse button state.
func (h *Handler) GetMouseState(btn seat.MouseButton) MouseStateCode {
	return h.m.GetMouseState(btn)
}

// SetMouseState sets current mouse button state.
func (h *Handler) SetMouseState(btn seat.MouseButton, st MouseStateCode) {
	h.m.SetMouseState(btn, st)
}

// ApplyQueuedLeftRelease completes a stationary tap after the GUI consumed
// its press. Other mouse input keeps its normal ordering.
func (h *Handler) ApplyQueuedLeftRelease() bool {
	return h.m.applyQueuedMouseRelease(NOX_MOUSE_LEFT)
}

// CompleteWorldLeftTap consumes a release queued with a press on the
// gameplay surface. The press remains available to the current game tick.
func (h *Handler) CompleteWorldLeftTap() bool {
	return h.m.completeWorldLeftTap()
}

// CoalesceWorldLeftTaps consumes adjacent completed taps that have the same
// gameplay action as the tap already delivered in this tick.
func (h *Handler) CoalesceWorldLeftTaps(sameActionAt func(image.Point) bool) {
	h.m.coalesceWorldLeftTaps(sameActionAt)
}

// MouseAction checks if specific mouse action can be triggered.
func (h *Handler) MouseAction(key keybind.Key, ev keybind.Event) bool {
	return h.m.MouseAction(key, ev)
}

// GetDistSlow reports whether the mouse has moved less than two pixels per poll for ten polls.
func (h *Handler) GetDistSlow() bool {
	return h.m.GetDistSlow()
}

// GetMouseWheel returns the legacy mouse wheel direction code.
func (h *Handler) GetMouseWheel() int {
	return h.m.GetMouseWheel()
}

// MouseWheelDelta returns the signed number of detents, positive for up.
func (h *Handler) MouseWheelDelta() int {
	return h.m.cur.wheel
}

// MouseWheelEvents counts the wheel events combined into this tick's delta.
func (h *Handler) MouseWheelEvents() int {
	return h.m.wheelEvents
}

func (h *Handler) ConsumeMouseWheel() {
	h.m.cur.wheel = 0
	h.m.wheelEvents = 0
}

// IsPressed checks if keyboard key is pressed.
func (h *Handler) IsPressed(key keybind.Key) bool {
	return h.k.IsPressed(key)
}

// KeyPressedThisTick reports a new, unhandled key press even if the key was
// released before the input tick finished.
func (h *Handler) KeyPressedThisTick(key keybind.Key) bool {
	if h.k.GetKeyFlag(key) {
		return false
	}
	for ev := range h.KeyboardEvents {
		if ev.Key() == key && ev.record.freshPress {
			return true
		}
	}
	return false
}

// IsReleased checks if keyboard key is released.
func (h *Handler) IsReleased(key keybind.Key) bool {
	return h.k.IsReleased(key)
}

// KeyModCtrl checks if Ctrl key is pressed.
func (h *Handler) KeyModCtrl() bool {
	return h.k.KeyModCtrl()
}

// KeyModAlt checks if Alt key is pressed.
func (h *Handler) KeyModAlt() bool {
	return h.k.KeyModAlt()
}

// KeyModShift checks if Shift key is pressed.
func (h *Handler) KeyModShift() bool {
	return h.k.KeyModShift()
}

// GetKeyFlag reports whether input consumers should skip the key.
func (h *Handler) GetKeyFlag(key keybind.Key) bool {
	return h.k.GetKeyFlag(key)
}

// SetKeyFlag sets the key's suppression state.
func (h *Handler) SetKeyFlag(key keybind.Key, suppressed bool) {
	h.k.SetFlagKey(key, suppressed)
}

// KeyboardKeys lists active keyboard keys.
func (h *Handler) KeyboardKeys() []keybind.Key {
	return h.k.KeyboardKeys()
}

// KeyboardEvents visits unsuppressed events in their original input order.
func (h *Handler) KeyboardEvents(yield func(KeyboardEvent) bool) {
	for i := range h.k.polledKeyEvents_6948B0 {
		record := &h.k.polledKeyEvents_6948B0[i]
		if record.code == 0 {
			return
		}
		if !record.suppressed && !yield(KeyboardEvent{record: record, keyboard: h.k}) {
			return
		}
	}
}

// SetTextInput enables or disables text input mode.
func (h *Handler) SetTextInput(enable bool) {
	if !enable {
		h.k.setIMEBuffer("")
	}
	h.inp.SetTextInput(enable)
}

// GetTextEditBuf returns the current uncommitted IME composition.
func (h *Handler) GetTextEditBuf() string {
	return h.k.GetInputEditBuffer()
}

// OnQuit registers a function that will be called when the user tries to close the game.
func (h *Handler) OnQuit(fnc func()) {
	h.onQuit = append(h.onQuit, fnc)
}

// OnToggleFullScreen registers a function that will be called when the user tries toggle fullscreen mode.
func (h *Handler) OnToggleFullScreen(fnc func()) {
	h.k.OnToggleFullScreen(fnc)
}

// OnKeyPress registers a function that will be called when a keyboard key is pressed.
func (h *Handler) OnKeyPress(fnc func(key keybind.Key)) {
	h.k.OnKeyPress(fnc)
}

// OnInputString registers a function that will be called on string input.
func (h *Handler) OnInputString(fnc func(str string)) {
	h.k.OnInputString(fnc)
}

// SetWinSize sets the viewport size of the window that accepts input events.
func (h *Handler) SetWinSize(rect image.Rectangle) {
	h.m.SetWinSize(rect)
}

// SetDrawWinSize sets the canvas size for the window. All mouse input positions will be scaled to this size.
func (h *Handler) SetDrawWinSize(sz image.Point) {
	h.m.SetDrawWinSize(sz)
}

// DrawPosToWindow converts a canvas position to the logical window coordinates
// accepted by absolute mouse events, including viewport offsets and scaling.
func (h *Handler) DrawPosToWindow(p image.Point) image.Point {
	return h.m.win.toWindowSpace(p)
}

// InputEvent handles a single input event.
func (h *Handler) InputEvent(ev seat.InputEvent) {
	switch ev := ev.(type) {
	case seat.WindowEvent:
		h.onWindow(ev)
	case *seat.MouseMoveEvent:
		h.m.MouseMove(ev)
	case *seat.MouseButtonEvent:
		h.m.MouseButton(ev)
	case *seat.MouseWheelEvent:
		h.m.MouseWheel(ev)
	case *seat.KeyboardEvent:
		queued := len(h.k.keyboardEventQueue)
		h.k.Keyboard(ev)
		h.pendingKey = h.pendingKey || len(h.k.keyboardEventQueue) > queued
	case *seat.TextEditEvent:
		h.k.TextEdit(ev)
	case *seat.TextInputEvent:
		h.k.TextInput(ev)
	}
}

func (h *Handler) onWindow(ev seat.WindowEvent) {
	switch ev {
	case seat.WindowClosed:
		for _, fnc := range h.onQuit {
			fnc()
		}
	case seat.WindowFocused:
		h.k.focusLost, h.m.focusLost = false, false
		h.log.Debug("focused")
	case seat.WindowUnfocused:
		h.k.focusLost, h.m.focusLost = true, true
		clear(h.k.imeReturnHeld[:])
		h.log.Debug("unfocused")
	}
}

func (h *Handler) Reset() {
	h.k.resetKeyStates_430140()
	h.m.noxResetMouseBuffer(h.inputTick_699148)
}

// PollPendingControls collects seat events without applying them or advancing
// the input sequence. Button, key and wheel events can wake a gameplay frame.
func (h *Handler) PollPendingControls() bool {
	h.PollPlatformInputEvents_4453A0()
	return h.pendingKey || h.m.hasPendingControls()
}

// PollPlatformInputEvents_4453A0 delivers platform events to the input queues.
// GAME.EXE PE32 file offset 0x0453A0.
func (h *Handler) PollPlatformInputEvents_4453A0() {
	h.inp.InputTick()
}

func (h *Handler) Tick() {
	h.PollPlatformInputEvents_4453A0()
	h.ReadMouseAndKeyboardEvents_4308A5()
}

// ReadMouseAndKeyboardEvents_4308A5 applies buffered input and advances its
// clock as in GAME.EXE 004308A5 through 004308BB.
func (h *Handler) ReadMouseAndKeyboardEvents_4308A5() {
	if h.m.readMouseEvents_4306A0(h.inputTick_699148, true) {
		h.lastInputActivityTick_69914C = h.inputTick_699148
	}
	if h.k.pollKeyEvents_430710(h.inputTick_699148) {
		h.lastInputActivityTick_69914C = h.inputTick_699148
	}
	h.pendingKey = false
	h.inputTick_699148++
}
