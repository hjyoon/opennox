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
}

type mouseEdgeTiming struct {
	id     uint64
	queued time.Time
}

func newMouseHandler(log *slog.Logger, chk bool) *mouseHandler {
	def := image.Point{X: seat.DefaultWidth, Y: seat.DefaultHeight}
	h := &mouseHandler{
		log:  log,
		chk:  chk,
		sens: 1.0,
	}
	h.win.init(def)
	return h
}

type mouseHandler struct {
	log    *slog.Logger
	chk    bool
	bounds image.Rectangle
	win    window
	pos    types.Pointf // float to make it cumulative for relative events

	sens float32

	distSlow bool // TODO: check what this does
	distCnt  int

	cur     noxMouseStateInt
	prev    noxMouseStateInt
	prevSeq uint
	prevBtn [3]image.Point

	buffer  [mouseEventBuf]noxMouseStateInt
	reading bool

	queue []noxMouseEvent // written and consumed on the seat's input thread

	timing bool
	edgeID uint64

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
	h.pushEvent(noxMouseEvent{
		Type:  noxMouseEventMotion,
		Pos:   h.win.toDrawSpace(h.pos.Point()),
		Wheel: 0,
	})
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
		attrs := []any{"id", h.edgeID, "button", MouseButton(typ - noxMouseEventLeft), "pressed", ev.Pressed}
		if !ev.Timestamp.IsZero() {
			attrs = append(attrs, "sdl_to_queue", now.Sub(ev.Timestamp))
		}
		h.log.Debug("mouse edge queued", attrs...)
	}
	h.pushEvent(edge)
}

func (h *mouseHandler) logMouseEdgeRead(edge noxMouseEvent, seq uint) {
	if edge.timing != nil {
		h.log.Debug("mouse edge read", "id", edge.timing.id, "tick", seq,
			"queue_wait", time.Since(edge.timing.queued))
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
	cur := &h.cur.btn[toMouseBtn(btn)]
	if h.timing && cur.state != 0 {
		button, state := cur.state.Split()
		if state != NOX_MOUSE_PRESSED {
			h.log.Debug("mouse edge dispatched", "button", button, "state", state,
				"tick", h.prevSeq, "consumed", st == 0)
		}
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
	if !isAbs {
		p = p.Add(h.getMousePos())
	}
	h.setMousePos(h.clampMousePos(p))
}

func (h *mouseHandler) clampMousePos(p image.Point) image.Point {
	if p.X > h.bounds.Max.X {
		p.X = h.bounds.Max.X
	}
	if p.X < h.bounds.Min.X {
		p.X = h.bounds.Min.X
	}

	if p.Y > h.bounds.Max.Y {
		p.Y = h.bounds.Max.Y
	}
	if p.Y < h.bounds.Min.Y {
		p.Y = h.bounds.Min.Y
	}
	return p
}

func (h *mouseHandler) noxResetMouseBuffer(cseq uint) {
	if h.timing && h.hasPendingControls() {
		h.log.Debug("pending mouse input reset", "tick", cseq, "events", len(h.queue))
	}
	h.queue = h.queue[:0]
	h.wheelRemainder = 0
	h.wheelEvents = 0
	h.buffer[0] = noxMouseStateInt{pos: h.cur.pos}
	h.buffer[0].btn[0].seq = 1
	h.buffer[0].btn[1].seq = 1
	h.buffer[0].btn[2].seq = 1
	h.nox_client_processMouseEvents_4302A0(cseq, 1, true)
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

func (h *mouseHandler) nox_client_mouseBtnStateApply(cseq uint, evt *noxMouseStateInt, pos image.Point, btn MouseButton) {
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
			cur.seq = cseq
			h.prevBtn[btn] = pos
		}
	} else {
		if int(cseq)-int(cur.seq) >= 15 || dx*dx+dy*dy >= 100 {
			cur.state = ToMouseState(btn, NOX_MOUSE_DRAG_END)
		} else {
			cur.state = ToMouseState(btn, NOX_MOUSE_UP)
		}
		cur.pressed = false
		cur.seq = cseq
	}
}

func (h *mouseHandler) applyQueuedMouseRelease(btn MouseButton) bool {
	cur := &h.cur.btn[btn]
	pos := h.cur.pos
	if !cur.pressed || cur.seq != h.prevSeq || cur.state != 0 || h.prevBtn[btn] != pos {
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
		h.nox_client_mouseBtnStateApply(h.prevSeq, &state, pos, btn)
		h.prev.btn[btn] = *cur
		h.logMouseEdgeRead(event, h.prevSeq)
		h.queue = h.queue[:copy(h.queue, h.queue[i+1:])]
		return true
	}
	return false
}

func (h *mouseHandler) completeWorldLeftTap() bool {
	press := &h.cur.btn[NOX_MOUSE_LEFT]
	if press.state != NOX_MOUSE_LEFT_DOWN || !press.pressed || press.seq != h.prevSeq {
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
		h.logMouseEdgeRead(event, h.prevSeq)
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
	for _, event := range h.queue[:lastRelease+1] {
		h.logMouseEdgeRead(event, h.prevSeq)
	}
	// Carry the latest position forward even when no other input follows.
	h.queue[lastRelease] = noxMouseEvent{Type: noxMouseEventMotion, Pos: h.queue[lastRelease].Pos}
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
	return h.distSlow
}

func (h *mouseHandler) nox_client_processMouseEvents_4302A0(cseq uint, evNum int, a2 bool) {
	if h.prevSeq != cseq {
		h.cur.btn[NOX_MOUSE_LEFT].state = 0
		h.cur.btn[NOX_MOUSE_RIGHT].state = 0
		h.cur.btn[NOX_MOUSE_MIDDLE].state = 0
		h.cur.wheel = 0
		h.prevSeq = cseq
	}
	num := 0
	if !h.chk {
		num = evNum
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
		h.nox_client_mouseBtnStateApply(cseq, ev, pos, NOX_MOUSE_LEFT)
		h.nox_client_mouseBtnStateApply(cseq, ev, pos, NOX_MOUSE_RIGHT)
		h.nox_client_mouseBtnStateApply(cseq, ev, pos, NOX_MOUSE_MIDDLE)
	}
	h.cur.dpos.X = pos.X - h.prev.pos.X
	h.cur.dpos.Y = pos.Y - h.prev.pos.Y
	if h.cur.dpos.X*h.cur.dpos.X+h.cur.dpos.Y*h.cur.dpos.Y >= 4 {
		h.distCnt = 0
		h.distSlow = false
	} else {
		h.distCnt++
		if h.distCnt >= 10 {
			h.distSlow = true
		}
	}
	if a2 { // TODO: this is weird
		h.prev = h.cur
	}
}

func (h *mouseHandler) nox_client_readMouseBuffer_4306A0(cseq uint, a1 bool) bool {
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
	if h.prevSeq == cseq {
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
		if !h.chk {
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
	h.nox_client_processMouseEvents_4302A0(cseq, n, a1)
	if h.timing {
		for _, e := range batch {
			h.logMouseEdgeRead(e, cseq)
		}
	}
	h.queue = append(batch[:0], h.queue...)
	h.reading = false
	return n > 0
}
