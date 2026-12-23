package input

import (
	"fmt"
	"image"
	"log/slog"
	"math"
	"slices"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

const mouseEventBuf = 256

type MouseButton int8

func (btn MouseButton) String() string {
	switch btn {
	case -1:
		return "None"
	case NOX_MOUSE_LEFT:
		return "Left"
	case NOX_MOUSE_RIGHT:
		return "Right"
	case NOX_MOUSE_MIDDLE:
		return "Middle"
	default:
		return fmt.Sprintf("MouseButton(%d)", int(btn))
	}
}

const (
	NOX_MOUSE_LEFT   = MouseButton(0)
	NOX_MOUSE_RIGHT  = MouseButton(1)
	NOX_MOUSE_MIDDLE = MouseButton(2)
)

// MouseButtonCount is the number of logical buttons accepted by the native
// input handler, not a count of physical buttons on the attached device.
// Wheel events have their own channel and are not mouse buttons.
const MouseButtonCount = len(noxMouseStateInt{}.btn)

type MouseState int8

func (s MouseState) String() string {
	switch s {
	case NOX_MOUSE_DOWN:
		return "Down"
	case NOX_MOUSE_DRAG_END:
		return "DragEnd"
	case NOX_MOUSE_UP:
		return "Up"
	case NOX_MOUSE_PRESSED:
		return "Pressed"
	default:
		return fmt.Sprintf("MouseState(%d)", int(s))
	}
}

const (
	NOX_MOUSE_DOWN     = MouseState(1)
	NOX_MOUSE_DRAG_END = MouseState(2)
	NOX_MOUSE_UP       = MouseState(3)
	NOX_MOUSE_PRESSED  = MouseState(4)
)

const (
	NOX_MOUSE_LEFT_DOWN       = MouseStateCode(4*(int(NOX_MOUSE_LEFT)+1) + int(NOX_MOUSE_DOWN))       // 5
	NOX_MOUSE_LEFT_DRAG_END   = MouseStateCode(4*(int(NOX_MOUSE_LEFT)+1) + int(NOX_MOUSE_DRAG_END))   // 6
	NOX_MOUSE_LEFT_UP         = MouseStateCode(4*(int(NOX_MOUSE_LEFT)+1) + int(NOX_MOUSE_UP))         // 7
	NOX_MOUSE_LEFT_PRESSED    = MouseStateCode(4*(int(NOX_MOUSE_LEFT)+1) + int(NOX_MOUSE_PRESSED))    // 8
	NOX_MOUSE_RIGHT_DOWN      = MouseStateCode(4*(int(NOX_MOUSE_RIGHT)+1) + int(NOX_MOUSE_DOWN))      // 9
	NOX_MOUSE_RIGHT_DRAG_END  = MouseStateCode(4*(int(NOX_MOUSE_RIGHT)+1) + int(NOX_MOUSE_DRAG_END))  // 10
	NOX_MOUSE_RIGHT_UP        = MouseStateCode(4*(int(NOX_MOUSE_RIGHT)+1) + int(NOX_MOUSE_UP))        // 11
	NOX_MOUSE_RIGHT_PRESSED   = MouseStateCode(4*(int(NOX_MOUSE_RIGHT)+1) + int(NOX_MOUSE_PRESSED))   // 12
	NOX_MOUSE_MIDDLE_DOWN     = MouseStateCode(4*(int(NOX_MOUSE_MIDDLE)+1) + int(NOX_MOUSE_DOWN))     // 13
	NOX_MOUSE_MIDDLE_DRAG_END = MouseStateCode(4*(int(NOX_MOUSE_MIDDLE)+1) + int(NOX_MOUSE_DRAG_END)) // 14
	NOX_MOUSE_MIDDLE_UP       = MouseStateCode(4*(int(NOX_MOUSE_MIDDLE)+1) + int(NOX_MOUSE_UP))       // 15
	NOX_MOUSE_MIDDLE_PRESSED  = MouseStateCode(4*(int(NOX_MOUSE_MIDDLE)+1) + int(NOX_MOUSE_PRESSED))  // 16
	NOX_MOUSE_WHEEL_UP        = MouseStateCode(19)
	NOX_MOUSE_WHEEL_DOWN      = MouseStateCode(20)
)

type MouseStateCode uint

func (st MouseStateCode) Split() (MouseButton, MouseState) {
	sti := int((st - 1) / 4)
	return MouseButton(sti - 1), MouseState(int(st-1)%4 + 1)
}

func ToMouseState(btn MouseButton, st MouseState) MouseStateCode {
	return MouseStateCode(4*(int(btn)+1) + int(st))
}

type noxMouseEventType uint

const (
	noxMouseEventMotion = noxMouseEventType(iota)
	noxMouseEventWheel
	noxMouseEventLeft
	noxMouseEventRight
	noxMouseEventMiddle
)

type noxMouseBtnInt struct {
	pressed bool
	state   MouseStateCode
	seq     uint
}

type noxMouseStateInt struct {
	pos   image.Point
	wheel int
	dpos  image.Point
	btn   [3]noxMouseBtnInt
}

type noxMouseEvent struct {
	Type    noxMouseEventType
	Pos     image.Point
	Wheel   int
	Pressed bool
	timing  *mouseEdgeTiming
	motion  *mouseMotionTiming
}

type mouseEdgeTiming struct {
	id     uint64
	queued time.Time
}

func newMouseHandler(log *slog.Logger, focusLost bool) *mouseHandler {
	def := image.Point{X: seat.DefaultWidth, Y: seat.DefaultHeight}
	h := &mouseHandler{
		log:       log,
		focusLost: focusLost,
		sens:      1.0,
	}
	h.win.init(def)
	return h
}

type mouseHandler struct {
	log       *slog.Logger
	focusLost bool // PE32 focus-loss word at 0068C74C.
	bounds    image.Rectangle
	win       window
	pos       types.Pointf // float to make it cumulative for relative events

	sens float32

	mouseNearlyStill_699140 bool // GAME.EXE 0043063C sets this after ten small movements.
	smallMotionCount_699154 int  // GAME.EXE 00430635 stores the count of consecutive movements under two pixels.

	cur                  noxMouseStateInt
	prev                 noxMouseStateInt
	processedTick_699158 uint // GAME.EXE 004302CC records the tick that cleared the button edges.
	prevBtn              [3]image.Point

	buffer  [mouseEventBuf]noxMouseStateInt
	reading bool

	queue []noxMouseEvent // written and consumed on the seat's input thread

	timing          bool
	edgeID          uint64
	trace           *inputtrace.Recorder
	appliedEdge     [MouseButtonCount]uint64
	motionID        uint64
	lastPress       uint64
	recentMotion    *mouseMotionTiming
	appliedMotionID uint64

	wheelRemainder float64
	wheelEvents    int
}

func (h *mouseHandler) MouseMove(ev *seat.MouseMoveEvent) {
	if ev.Relative {
		dp := ev.Rel.Mul(h.sens)
		h.pos = h.pos.Add(dp)
		h.pos = clampf(h.win.view, h.pos)
	} else {
		h.pos = types.Point2f(ev.Pos)
	}
	event := noxMouseEvent{
		Type: noxMouseEventMotion,
		Pos:  h.win.toDrawSpace(h.pos.Point()),
	}
	if h.trace != nil {
		h.motionID++
		event.motion = &mouseMotionTiming{
			id: h.motionID, pressID: h.lastPress, queued: time.Now(), source: ev.Timestamp,
		}
		h.recentMotion = event.motion
	}
	h.pushEvent(event)
}

func toMouseBtn(v seat.MouseButton) MouseButton {
	switch v {
	case seat.MouseButtonLeft:
		return NOX_MOUSE_LEFT
	case seat.MouseButtonRight:
		return NOX_MOUSE_RIGHT
	case seat.MouseButtonMiddle:
		return NOX_MOUSE_MIDDLE
	}
	return MouseButton(-1)
}

func (h *mouseHandler) MouseButton(ev *seat.MouseButtonEvent) {
	var typ noxMouseEventType
	switch ev.Button {
	case seat.MouseButtonLeft:
		typ = noxMouseEventLeft
	case seat.MouseButtonRight:
		typ = noxMouseEventRight
	case seat.MouseButtonMiddle:
		typ = noxMouseEventMiddle
	default:
		panic(ev.Button)
	}
	edge := noxMouseEvent{
		Type:    typ,
		Pos:     h.win.toDrawSpace(h.pos.Point()),
		Pressed: ev.Pressed,
	}
	if h.timing {
		h.edgeID++
		now := time.Now()
		edge.timing = &mouseEdgeTiming{id: h.edgeID, queued: now}
		if h.trace != nil && ev.Pressed {
			h.lastPress = h.edgeID
		}
		attrs := []any{"id", h.edgeID, "button", MouseButton(typ - noxMouseEventLeft), "pressed", ev.Pressed}
		if !ev.Timestamp.IsZero() {
			attrs = append(attrs, "sdl_to_queue", now.Sub(ev.Timestamp))
		}
		h.log.Debug("mouse edge queued", attrs...)
		if h.trace != nil {
			h.traceMouseSource(edge, ev, now)
		}
	}
	h.pushEvent(edge)
}

func (h *mouseHandler) logMouseEdgeRead(edge noxMouseEvent, seq uint) {
	if edge.timing != nil {
		h.log.Debug("mouse edge read", "id", edge.timing.id, "tick", seq,
			"queue_wait", time.Since(edge.timing.queued))
	}
}

func (h *mouseHandler) traceMouseSource(edge noxMouseEvent, ev *seat.MouseButtonEvent, now time.Time) {
	record := mouseTraceEvent(edge, 0, "sdl_event")
	if !ev.Timestamp.IsZero() {
		record.At = ev.Timestamp
		h.trace.Record(record)
	}
	record.Stage, record.At = "queued", now
	h.trace.Record(record)
	// SDL may associate an AppKit sample after it finishes the poll batch.
	if ev.NativeTiming != nil {
		ev.NativeTiming.Resolve = func(at, dispatch time.Time) {
			if at.IsZero() {
				h.traceMouseEdge(edge, 0, "appkit_unmatched")
				return
			}
			event := mouseTraceEvent(edge, 0, "appkit_event")
			event.At = at
			h.trace.Record(event)
			event.Stage, event.At = "appkit_dispatch", dispatch
			h.trace.Record(event)
		}
	}
}

func mouseTraceEvent(edge noxMouseEvent, tick uint, stage string) inputtrace.Event {
	direction := "up"
	if edge.Pressed {
		direction = "down"
	}
	return inputtrace.Event{
		Stage: stage, ID: edge.timing.id, Tick: tick,
		Button: MouseButton(edge.Type - noxMouseEventLeft).String(), Edge: direction,
	}
}

func (h *mouseHandler) traceMouseEdge(edge noxMouseEvent, tick uint, stage string) {
	if h.trace != nil && edge.timing != nil {
		h.trace.Record(mouseTraceEvent(edge, tick, stage))
	}
}

func (h *mouseHandler) MouseWheel(ev *seat.MouseWheelEvent) {
	steps := ev.Wheel
	if ev.PreciseY != 0 {
		var whole float64
		whole, h.wheelRemainder = math.Modf(h.wheelRemainder + ev.PreciseY)
		steps = int(whole)
	}
	if steps == 0 {
		return
	}
	h.pushEvent(noxMouseEvent{
		Type:  noxMouseEventWheel,
		Pos:   h.win.toDrawSpace(h.pos.Point()),
		Wheel: steps,
	})
}

func (h *mouseHandler) GetSensitivity() float32 {
	return h.sens
}

func (h *mouseHandler) SetSensitivity(v float32) {
	if v <= 0 {
		v = 1
	}
	h.sens = v
}

func (h *mouseHandler) IsMousePressed(btn seat.MouseButton) bool {
	return h.cur.btn[toMouseBtn(btn)].pressed
}

func (h *mouseHandler) GetMouseState(btn seat.MouseButton) MouseStateCode {
	return h.cur.btn[toMouseBtn(btn)].state
}

func (h *mouseHandler) SetMouseState(btn seat.MouseButton, st MouseStateCode) {
	i := toMouseBtn(btn)
	cur := &h.cur.btn[i]
	if h.timing && cur.state != 0 {
		button, state := cur.state.Split()
		if state != NOX_MOUSE_PRESSED {
			h.log.Debug("mouse edge dispatched", "button", button, "state", state,
				"tick", h.processedTick_699158, "consumed", st == 0)
		}
	}
	if id := h.appliedEdge[i]; id != 0 && st != cur.state {
		h.trace.Record(inputtrace.Event{Stage: "cursor_consumed", ID: id, Tick: h.processedTick_699158})
		h.appliedEdge[i] = 0
	}
	cur.state = st
}

func (h *mouseHandler) SetWinSize(rect image.Rectangle) {
	h.win.SetWinSize(rect)
}

func (h *mouseHandler) SetDrawWinSize(sz image.Point) {
	h.win.SetDrawWinSize(sz)
	h.setMouseBounds(image.Rect(0, 0, sz.X-1, sz.Y-1))
}

func (h *mouseHandler) pushEvent(e noxMouseEvent) {
	// Relative deltas have already been accumulated in h.pos. Coalesce a run
	// of motion so it cannot crowd out a following button or wheel event.
	if n := len(h.queue); n > 0 && e.Type == noxMouseEventMotion && h.queue[n-1].Type == noxMouseEventMotion {
		h.queue[n-1] = e
		return
	}
	h.queue = append(h.queue, e)
}

func (h *mouseHandler) hasPendingControls() bool {
	for _, e := range h.queue {
		if e.Type != noxMouseEventMotion {
			return true
		}
	}
	return false
}

func (h *mouseHandler) SetMouseBounds(r image.Rectangle) {
	h.setMouseBounds(r)
}

func (h *mouseHandler) setMouseBounds(r image.Rectangle) {
	if h.bounds != r {
		h.log.Info("mouse bounds", "rect", r)
	}
	h.bounds = r
}

func (h *mouseHandler) getMousePos() image.Point {
	return h.cur.pos
}

func (h *mouseHandler) getMouseRel() image.Point {
	return h.cur.dpos
}

func (h *mouseHandler) setMousePos(p image.Point) {
	h.cur.pos = p
}

func (h *mouseHandler) GetMousePos() image.Point {
	return h.getMousePos()
}

func (h *mouseHandler) GetMouseRel() image.Point {
	return h.getMouseRel()
}

func (h *mouseHandler) GetMouseWheel() int {
	if h.cur.wheel > 0 {
		return int(NOX_MOUSE_WHEEL_UP)
	}
	if h.cur.wheel < 0 {
		return int(NOX_MOUSE_WHEEL_DOWN)
	}
	return 0
}

func (h *mouseHandler) ChangeMousePos(p image.Point, isAbs bool) image.Point {
	h.changeMousePos(p, isAbs)
	h.appliedMotionID = 0
	pos := h.win.toWindowSpace(h.cur.pos)
	// Relative movement, button and wheel events also use this position.
	h.pos = types.Point2f(pos)
	// A standalone move left in the previous input batch predates the warp.
	if n := len(h.queue); n > 0 && h.queue[n-1].Type == noxMouseEventMotion {
		h.queue = h.queue[:n-1]
	}
	return pos
}

func (h *mouseHandler) changeMousePos(p image.Point, isAbs bool) {
	// GAME.EXE 00430A00 adds the offset as signed DWORDs before clamping.
	x, y := int32(p.X), int32(p.Y)
	if !isAbs {
		current := h.getMousePos()
		x += int32(current.X)
		y += int32(current.Y)
	}
	h.setMousePos(h.clampMousePos(image.Pt(int(x), int(y))))
}

func (h *mouseHandler) clampMousePos(p image.Point) image.Point {
	if p.X > h.bounds.Max.X {
		p.X = h.bounds.Max.X
	} else if p.X < h.bounds.Min.X {
		p.X = h.bounds.Min.X
	}

	if p.Y > h.bounds.Max.Y {
		p.Y = h.bounds.Max.Y
	} else if p.Y < h.bounds.Min.Y {
		p.Y = h.bounds.Min.Y
	}
	return p
}

func (h *mouseHandler) noxResetMouseBuffer(inputTick uint) {
	if h.timing && h.hasPendingControls() {
		h.log.Debug("pending mouse input reset", "tick", inputTick, "events", len(h.queue))
	}
	if h.trace != nil {
		for _, edge := range h.queue {
			h.traceMouseEdge(edge, inputTick, "discarded_on_reset")
		}
		h.appliedEdge = [MouseButtonCount]uint64{}
		h.recentMotion = nil
		h.appliedMotionID, h.lastPress = 0, 0
	}
	h.queue = h.queue[:0]
	h.wheelRemainder = 0
	h.wheelEvents = 0
	h.buffer[0] = noxMouseStateInt{pos: h.cur.pos}
	h.buffer[0].btn[0].seq = 1
	h.buffer[0].btn[1].seq = 1
	h.buffer[0].btn[2].seq = 1
	h.applyMouseEvents_4302A0(inputTick, 1, true)
}

func (h *mouseHandler) nox_client_mouseBtnStateReset(btn MouseButton) {
	cur := &h.cur.btn[btn]
	prev := &h.prev.btn[btn]
	// A later motion or other button event can share a tick with a fresh edge.
	// Synthesize a held state only when the current batch has no state yet.
	if cur.state == 0 && cur.pressed && (prev.state == ToMouseState(btn, NOX_MOUSE_DOWN) || prev.state == ToMouseState(btn, NOX_MOUSE_PRESSED)) {
		cur.state = ToMouseState(btn, NOX_MOUSE_PRESSED)
	}
}

func (h *mouseHandler) nox_client_mouseBtnState_430230() {
	h.nox_client_mouseBtnStateReset(NOX_MOUSE_LEFT)
	h.nox_client_mouseBtnStateReset(NOX_MOUSE_RIGHT)
	h.nox_client_mouseBtnStateReset(NOX_MOUSE_MIDDLE)
}

func (h *mouseHandler) decodeMouseEvent(me noxMouseEvent, e *noxMouseStateInt) {
	*e = noxMouseStateInt{pos: me.Pos}
	switch me.Type {
	case noxMouseEventWheel:
		e.wheel = me.Wheel
	case noxMouseEventLeft, noxMouseEventRight, noxMouseEventMiddle:
		e.btn[me.Type-noxMouseEventLeft] = noxMouseBtnInt{pressed: me.Pressed, seq: 1}
	}
}

func (h *mouseHandler) nox_client_mouseBtnStateApply(inputTick uint, evt *noxMouseStateInt, pos image.Point, btn MouseButton) {
	ev := &evt.btn[btn]
	cur := &h.cur.btn[btn]
	prevPos := h.prevBtn[btn]

	if ev.seq == 0 {
		h.nox_client_mouseBtnStateReset(btn)
		return
	}
	if cur.pressed == ev.pressed {
		return
	}
	dx := pos.X - prevPos.X
	dy := pos.Y - prevPos.Y
	if ev.pressed {
		if cur.state != ToMouseState(btn, NOX_MOUSE_UP) {
			cur.state = ToMouseState(btn, NOX_MOUSE_DOWN)
			cur.pressed = true
			cur.seq = inputTick
			h.prevBtn[btn] = pos
		}
	} else {
		if int(inputTick)-int(cur.seq) >= 15 || dx*dx+dy*dy >= 100 {
			cur.state = ToMouseState(btn, NOX_MOUSE_DRAG_END)
		} else {
			cur.state = ToMouseState(btn, NOX_MOUSE_UP)
		}
		cur.pressed = false
		cur.seq = inputTick
	}
}

func (h *mouseHandler) applyQueuedMouseRelease(btn MouseButton) bool {
	cur := &h.cur.btn[btn]
	pos := h.cur.pos
	if !cur.pressed || cur.seq != h.processedTick_699158 || cur.state != 0 || h.prevBtn[btn] != pos {
		return false
	}
	for i, event := range h.queue {
		if h.clampMousePos(event.Pos) != pos {
			return false
		}
		if event.Type == noxMouseEventMotion {
			continue
		}
		if event.Type != noxMouseEventLeft+noxMouseEventType(btn) || event.Pressed {
			return false
		}
		var state noxMouseStateInt
		h.decodeMouseEvent(event, &state)
		h.nox_client_mouseBtnStateApply(h.processedTick_699158, &state, pos, btn)
		h.prev.btn[btn] = *cur
		h.logMouseEdgeRead(event, h.processedTick_699158)
		h.traceMouseEdge(event, h.processedTick_699158, "applied")
		if h.trace != nil && event.timing != nil {
			h.appliedEdge[btn] = event.timing.id
		}
		h.queue = h.queue[:copy(h.queue, h.queue[i+1:])]
		return true
	}
	return false
}

func (h *mouseHandler) completeWorldLeftTap() bool {
	press := &h.cur.btn[NOX_MOUSE_LEFT]
	if press.state != NOX_MOUSE_LEFT_DOWN || !press.pressed || press.seq != h.processedTick_699158 {
		return false
	}
	for i, event := range h.queue {
		if event.Type == noxMouseEventMotion {
			continue
		}
		if event.Type != noxMouseEventLeft || event.Pressed {
			return false
		}
		// Gameplay reads the press and has no release action. Keep the
		// motion and press position and leave later controls in order.
		press.pressed = false
		h.prev.btn[NOX_MOUSE_LEFT] = *press
		h.logMouseEdgeRead(event, h.processedTick_699158)
		h.traceMouseEdge(event, h.processedTick_699158, "world_release_completed")
		h.queue = slices.Delete(h.queue, i, i+1)
		return true
	}
	return false
}

func (h *mouseHandler) coalesceWorldLeftTaps(sameActionAt func(image.Point) bool) {
	lastRelease := -1
	var pressPos image.Point
	pressed := false
	for i, event := range h.queue {
		if event.Type == noxMouseEventMotion {
			continue
		}
		if event.Type != noxMouseEventLeft || pressed == event.Pressed {
			break
		}
		pressed = event.Pressed
		if pressed {
			pressPos = h.clampMousePos(event.Pos)
			continue
		}
		if !sameActionAt(pressPos) {
			break
		}
		lastRelease = i
	}
	if lastRelease < 0 {
		return
	}
	pos := h.queue[lastRelease].Pos
	var motion *mouseMotionTiming
	for _, event := range h.queue[:lastRelease+1] {
		h.logMouseEdgeRead(event, h.processedTick_699158)
		h.traceMouseEdge(event, h.processedTick_699158, "coalesced_world_tap")
		if event.Pos != pos {
			motion = nil
		} else if event.motion != nil {
			motion = event.motion
		}
	}
	// Carry the latest position forward even when no other input follows.
	h.queue[lastRelease] = noxMouseEvent{Type: noxMouseEventMotion, Pos: pos, motion: motion}
	h.queue = slices.Delete(h.queue, 0, lastRelease)
}

func (h *mouseHandler) MouseAction(key keybind.Key, ev keybind.Event) bool {
	if key == keybind.KeyLeftMouse {
		btn := NOX_MOUSE_LEFT
		state := h.GetMouseState(seat.MouseButtonLeft)
		if state != ToMouseState(btn, NOX_MOUSE_DOWN) && state != ToMouseState(btn, NOX_MOUSE_PRESSED) {
			return true
		}
		if state == ToMouseState(btn, NOX_MOUSE_PRESSED) && ev == 1 {
			return true
		}
	} else if key == keybind.KeyMiddleMouse {
		btn := NOX_MOUSE_MIDDLE
		state := h.GetMouseState(seat.MouseButtonMiddle)
		if state != ToMouseState(btn, NOX_MOUSE_DOWN) && state != ToMouseState(btn, NOX_MOUSE_PRESSED) {
			return true
		}
		if state == ToMouseState(btn, NOX_MOUSE_PRESSED) && ev == 1 {
			return true
		}
	} else if key == keybind.KeyRightMouse {
		btn := NOX_MOUSE_RIGHT
		state := h.GetMouseState(seat.MouseButtonRight)
		if state != ToMouseState(btn, NOX_MOUSE_DOWN) && state != ToMouseState(btn, NOX_MOUSE_PRESSED) {
			return true
		}
		if state == ToMouseState(btn, NOX_MOUSE_PRESSED) && ev == 1 {
			return true
		}
	} else if key == keybind.KeyMouseWheelUp {
		if h.GetMouseWheel() != int(NOX_MOUSE_WHEEL_UP) {
			return true
		}
	} else if key == keybind.KeyMouseWheelDown {
		if h.GetMouseWheel() != int(NOX_MOUSE_WHEEL_DOWN) {
			return true
		}
	}
	return false
}

func (h *mouseHandler) GetDistSlow() bool {
	return h.mouseNearlyStill_699140
}

func (h *mouseHandler) applyMouseEvents_4302A0(inputTick uint, eventCount int, savePreviousState bool) {
	if h.processedTick_699158 != inputTick {
		if h.trace != nil {
			h.appliedEdge = [MouseButtonCount]uint64{}
		}
		h.cur.btn[NOX_MOUSE_LEFT].state = 0
		h.cur.btn[NOX_MOUSE_RIGHT].state = 0
		h.cur.btn[NOX_MOUSE_MIDDLE].state = 0
		h.cur.wheel = 0
		h.processedTick_699158 = inputTick
	}
	num := 0
	if !h.focusLost {
		num = eventCount
		if num == 0 {
			h.nox_client_mouseBtnState_430230()
		}
	}
	pos := h.cur.pos
	for i := 0; i < num; i++ {
		ev := &h.buffer[i]
		// apply absolute mouse pos
		h.changeMousePos(ev.pos, true)
		h.cur.wheel += ev.wheel

		// variable needs to be updated as well
		pos = h.cur.pos

		// apply button states
		h.nox_client_mouseBtnStateApply(inputTick, ev, pos, NOX_MOUSE_LEFT)
		h.nox_client_mouseBtnStateApply(inputTick, ev, pos, NOX_MOUSE_RIGHT)
		h.nox_client_mouseBtnStateApply(inputTick, ev, pos, NOX_MOUSE_MIDDLE)
	}
	h.cur.dpos.X = pos.X - h.prev.pos.X
	h.cur.dpos.Y = pos.Y - h.prev.pos.Y
	if h.cur.dpos.X*h.cur.dpos.X+h.cur.dpos.Y*h.cur.dpos.Y >= 4 {
		h.smallMotionCount_699154 = 0
		h.mouseNearlyStill_699140 = false
	} else {
		h.smallMotionCount_699154++
		if h.smallMotionCount_699154 >= 10 {
			h.mouseNearlyStill_699140 = true
		}
	}
	if savePreviousState {
		// GAME.EXE 0043068F copies the current mouse state into the previous buffer.
		h.prev = h.cur
	}
}

func (h *mouseHandler) readMouseEvents_4306A0(inputTick uint, savePreviousState bool) bool {
	if h.reading {
		return false
	}
	h.reading = true
	// The GUI and gameplay consume one state per button and one cursor
	// position per tick. Keep subsequent transitions and movement queued so
	// taps and wheel input reach the window under the cursor at the time.
	var changed [MouseButtonCount]bool
	var hasButtonEdge bool
	buttonPos := h.cur.pos
	var wheel int
	wheelPos := h.cur.pos
	h.wheelEvents = 0
	if h.processedTick_699158 == inputTick {
		// An input reset can already have emitted releases for this tick.
		wheel = h.cur.wheel
		for i, btn := range h.cur.btn {
			changed[i] = btn.state != 0 && btn.state != ToMouseState(MouseButton(i), NOX_MOUSE_PRESSED)
			hasButtonEdge = hasButtonEdge || changed[i]
		}
	}
	n := 0
	for _, e := range h.queue {
		if n == len(h.buffer) {
			break
		}
		if !h.focusLost {
			p := h.clampMousePos(e.Pos)
			if (hasButtonEdge && p != buttonPos) || (wheel != 0 && p != wheelPos) {
				break
			}
			if e.Type == noxMouseEventWheel {
				if wheel != 0 && (wheel > 0) != (e.Wheel > 0) {
					break
				}
				wheel, wheelPos = e.Wheel, p
				h.wheelEvents++
			}
			if e.Type >= noxMouseEventLeft {
				btn := e.Type - noxMouseEventLeft
				if changed[btn] {
					break
				}
				if h.cur.btn[btn].pressed != e.Pressed {
					changed[btn] = true
					hasButtonEdge = true
					buttonPos = p
				}
			}
		}
		h.decodeMouseEvent(e, &h.buffer[n])
		n++
	}
	batch := h.queue[:n]
	h.queue = h.queue[n:]
	oldPosition := h.cur.pos
	var before [MouseButtonCount]noxMouseBtnInt
	if h.trace != nil {
		before = h.cur.btn
	}
	h.applyMouseEvents_4302A0(inputTick, n, savePreviousState)
	if h.trace != nil {
		h.traceMotionBatch(batch, oldPosition, inputTick)
	}
	if h.timing {
		for _, e := range batch {
			h.logMouseEdgeRead(e, inputTick)
			if h.trace == nil || e.timing == nil {
				continue
			}
			btn := e.Type - noxMouseEventLeft
			stage := "ignored_edge"
			if before[btn].pressed != e.Pressed && h.cur.btn[btn].pressed == e.Pressed {
				h.appliedEdge[btn] = e.timing.id
				stage = "applied"
			}
			h.traceMouseEdge(e, inputTick, stage)
		}
	}
	h.queue = append(batch[:0], h.queue...)
	h.reading = false
	return n > 0
}
