package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	RegisterWindowEvent(WindowInit{}, func(a1, a2 uintptr) WindowEvent {
		if a1 != 0 || a2 != 0 {
			panic("unexpected event")
		}
		return WindowInit{}
	})
	RegisterWindowEvent(WindowDestroy{}, func(a1, a2 uintptr) WindowEvent {
		if a1 != 0 || a2 != 0 {
			panic("unexpected event")
		}
		return WindowDestroy{}
	})
	RegisterWindowEvent(WindowKeyPress{}, func(a1, a2 uintptr) WindowEvent {
		return WindowKeyPress{Key: keybind.Key(a1), Pressed: a2 >= 2}
	})
	RegisterWindowEvent(WindowNewChild{}, func(a1, a2 uintptr) WindowEvent {
		if a2 != 0 {
			panic("unexpected event")
		}
		return WindowNewChild{ID: uint(a1)}
	})
	RegisterWindowEvent(WindowFocus(false), func(a1, a2 uintptr) WindowEvent {
		if a2 != 0 {
			panic("unexpected event")
		}
		return WindowFocus(a1 != 0)
	})
}

func EventRespBool(r WindowEventResp) bool {
	if r == nil {
		return false
	}
	return r.EventRespC() != 0
}

func EventRespInt(r WindowEventResp) int {
	if r == nil {
		return 0
	}
	// Integer procedures preserve the 32-bit C int result in the low word.
	// Interpret its sign here. Pointer responses use EventRespPtr.
	return int(int32(uint32(r.EventRespC())))
}

func EventRespPtr(r WindowEventResp) unsafe.Pointer {
	if r == nil {
		return nil
	}
	return unsafe.Pointer(r.EventRespC())
}

type WindowEvent interface {
	EventCode() int
	EventArgsC() (a1, a2 uintptr)
}

var winEventTypes = make(map[int]windowEventDecoder)

type WindowEventTypeFunc func(a1, a2 uintptr) WindowEvent

type windowEventDecoder struct {
	words   WindowEventTypeFunc
	pointer func(unsafe.Pointer, uintptr) WindowEvent
}

func RegisterWindowEvent(typ WindowEvent, fnc WindowEventTypeFunc) {
	registerWindowEvent(typ, windowEventDecoder{words: fnc})
}

// RegisterWindowPointerEvent supplies a decoder for an event with a pointer
// in its first argument slot.
func RegisterWindowPointerEvent(typ WindowEvent, decode func(unsafe.Pointer, uintptr) WindowEvent) {
	registerWindowEvent(typ, windowEventDecoder{
		words: func(a1, a2 uintptr) WindowEvent {
			return decode(alloc.PointerFromNativeWord(a1), a2)
		},
		pointer: decode,
	})
}

func registerWindowEvent(typ WindowEvent, decoder windowEventDecoder) {
	ev := typ.EventCode()
	if winEventTypes[ev].words != nil && decoder.words != nil {
		panic("already registered")
	}
	winEventTypes[ev] = decoder
}

// AsWindowPointerEvent carries a Go caller's pointer through event dispatch.
func AsWindowPointerEvent(ev int, a1 unsafe.Pointer, a2 uintptr) WindowEvent {
	decoder := winEventTypes[ev]
	if decoder.pointer != nil {
		return decoder.pointer(a1, a2)
	}
	if decoder.words != nil {
		return decoder.words(uintptr(a1), a2)
	}
	return &windowPointerEvent{event: ev, pointer: a1, word: a2}
}

type windowPointerEvent struct {
	event   int
	pointer unsafe.Pointer
	word    uintptr
}

func (ev *windowPointerEvent) EventCode() int                 { return ev.event }
func (ev *windowPointerEvent) EventArgsC() (uintptr, uintptr) { return uintptr(ev.pointer), ev.word }
func (ev *windowPointerEvent) EventArg1Pointer() unsafe.Pointer {
	return ev.pointer
}

func windowEventArg1Pointer(ev WindowEvent, word uintptr) unsafe.Pointer {
	if typed, ok := ev.(interface{ EventArg1Pointer() unsafe.Pointer }); ok {
		return typed.EventArg1Pointer()
	}
	return alloc.PointerFromNativeWord(word)
}

func AsWindowEvent(ev int, a1, a2 uintptr) WindowEvent {
	if fnc := winEventTypes[ev].words; fnc != nil {
		return fnc(a1, a2)
	}
	if (ev >= int(input.NOX_MOUSE_LEFT_DOWN) && ev <= int(input.NOX_MOUSE_MIDDLE_PRESSED)) ||
		ev == int(input.NOX_MOUSE_WHEEL_UP) || ev == int(input.NOX_MOUSE_WHEEL_DOWN) {
		if a2 != 0 {
			panic("unexpected event")
		}
		sx := uint16(a1 >> 0)
		sy := uint16(a1 >> 16)
		pos := image.Point{X: int(sx), Y: int(sy)}
		return &WindowMouseState{State: input.MouseStateCode(ev), Pos: pos}
	}
	switch ev {
	case 17, 18:
		sx := uint16(a1 >> 0)
		sy := uint16(a1 >> 16)
		pos := image.Point{X: int(sx), Y: int(sy)}
		return &WindowMouseUnk{Event: ev, Pos: pos}
	}
	return &RawEvent{Event: ev, Arg1: a1, Arg2: a2}
}

var _ WindowEvent = &RawEvent{}

type RawEvent struct {
	Event      int
	Arg1, Arg2 uintptr
}

func (ev *RawEvent) EventCode() int { return ev.Event }
func (ev *RawEvent) EventArgsC() (uintptr, uintptr) {
	return ev.Arg1, ev.Arg2
}

var _ WindowEvent = WindowInit{}

type WindowInit struct{}

func (WindowInit) EventCode() int { return 1 }
func (ev WindowInit) EventArgsC() (uintptr, uintptr) {
	return 0, 0
}

var _ WindowEvent = WindowDestroy{}

type WindowDestroy struct {
	Targ *Window
}

func (WindowDestroy) EventCode() int { return 2 }
func (ev WindowDestroy) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Targ.C())), 0
}

var _ WindowEvent = &WindowMouseState{}

type WindowMouseState struct {
	State input.MouseStateCode
	Pos   image.Point
	Wheel int // Signed detents, positive for up. Legacy events carry only State.
}

func (ev *WindowMouseState) WheelDelta() int {
	switch ev.State {
	case input.NOX_MOUSE_WHEEL_UP:
		return max(ev.Wheel, 1)
	case input.NOX_MOUSE_WHEEL_DOWN:
		return min(ev.Wheel, -1)
	default:
		return 0
	}
}

func (ev *WindowMouseState) EventCode() int { return int(ev.State) }
func (ev *WindowMouseState) EventArgsC() (uintptr, uintptr) {
	sx := uint16(ev.Pos.X)
	sy := uint16(ev.Pos.Y)
	spos := uintptr(uint32(sx) | (uint32(sy) << 16))
	return spos, 0
}

var _ WindowEvent = &WindowMouseUnk{}

type WindowMouseUnk struct {
	Event int
	Pos   image.Point
}

func (ev *WindowMouseUnk) EventCode() int { return ev.Event }
func (ev *WindowMouseUnk) EventArgsC() (uintptr, uintptr) {
	sx := uint16(ev.Pos.X)
	sy := uint16(ev.Pos.Y)
	spos := uintptr(uint32(sx) | (uint32(sy) << 16))
	return spos, 0
}

var _ WindowEvent = WindowKeyPress{}

type WindowKeyPress struct {
	Key     keybind.Key
	Pressed bool
}

func (WindowKeyPress) EventCode() int { return 21 }
func (ev WindowKeyPress) EventArgsC() (uintptr, uintptr) {
	if ev.Pressed {
		return uintptr(ev.Key), 2
	}
	return uintptr(ev.Key), 1
}

var _ WindowEvent = WindowNewChild{}

type WindowNewChild struct {
	ID uint
}

func (WindowNewChild) EventCode() int { return 22 }
func (ev WindowNewChild) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.ID), 0
}

var _ WindowEvent = WindowFocus(false)

type WindowFocus bool

func (WindowFocus) EventCode() int { return 23 }
func (ev WindowFocus) EventArgsC() (uintptr, uintptr) {
	if ev {
		return 1, 0
	}
	return 0, 0
}

type WindowEventResp interface {
	EventRespC() uintptr
}

var _ WindowEventResp = RawEventResp(0)

type RawEventResp uintptr

func (r RawEventResp) EventRespC() uintptr {
	return uintptr(r)
}
