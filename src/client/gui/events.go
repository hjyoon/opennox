package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Window messages used by the mouse dispatcher and widget procedures in GAME.EXE.
const (
	EventMouseEnter  = 17 // 0046BD8E sends enter to the new hovered window.
	EventMouseLeave  = 18 // 0046BD68 sends leave to the previous hovered window.
	EventKeyPress    = 21 // 004C3EB0 handles key transitions during input capture.
	EventWindowFocus = 23 // 004C3A90 acknowledges focus changes.
)

const (
	EventControlHeld         = 0x4000 // 004A8580 reports a held left button.
	EventControlFocusChanged = 0x4003 // 004887B0 forwards the focus word and control ID.
	EventWindowResized       = 0x4004 // 0046AB55 sends the new width and height.
	EventControlMouseEnter   = 0x4005 // 004A8522 reports mouse entry.
	EventControlMouseLeave   = 0x4006 // 004A8560 reports mouse exit.
	EventControlActivated    = 0x4007 // 004A85B3 reports activation.
	EventSliderChanged       = 0x4009 // 004B49C1 reports a slider value during input.
	EventSliderSetValue      = 0x400A // 004B5167 and 004B54B8 accept a signed value.
	EventSliderSetRange      = 0x400B // 004B5124 and 004B546C take signed endpoints.
	EventSliderCommitted     = 0x400C // 004B544B reports the value at slider activation.
)

const (
	EventListAddText             = 0x400D // 004A34B8 inserts UTF-16 text.
	EventListDeleteItem          = 0x400E // 004A33C1 removes a row.
	EventListClear               = 0x400F // 004A332F clears the list.
	EventListSelection           = 0x4010 // 004A2B22 reports the resulting selection, 004A2EF4 reports the toggled row.
	EventListSecondaryClick      = 0x4011 // 004A2BB2 and 004A2FC8 report the row under a right click.
	EventListSetInsertIndex      = 0x4012 // 004A36B7 stores the insertion index.
	EventListSetSelection        = 0x4013 // 004A37E3 sets the selection.
	EventListGetSelection        = 0x4014 // 004A3990 returns selection state.
	EventListToggleSelection     = 0x4015 // 004A3768 toggles a row.
	EventListGetItemText         = 0x4016 // 0046AF50 queries a row. 004A3702 returns its text address.
	EventListSetItemText         = 0x4017 // 004A371C replaces a row's text.
	EventListSetScrollUpButton   = 0x4018 // 004A399D assigns the upper scroll button.
	EventListSetScrollDownButton = 0x4019 // 004A39AB assigns the lower scroll button.
	EventListSetScrollbar        = 0x401A // 004A39B9 assigns the scroll slider.
	EventListTrimFirstRows       = 0x401B // 004A38D4 removes leading rows.
	EventListScrollToRow         = 0x401C // 004A39C7 sets the top visible row.
)

const (
	EventEntryGetData = 0x401D // 0048871B returns the data record beginning with the text buffer.
	EventEntrySetText = 0x401E // 004887EC replaces the text.
	EventEntryCommit  = 0x401F // 00487DE4 notifies the owner on Return.
)

func init() {
	RegisterWindowEvent(WindowInit{}, func(reservedWord1, reservedWord2 uintptr) WindowEvent {
		if reservedWord1 != 0 || reservedWord2 != 0 {
			panic("unexpected event")
		}
		return WindowInit{}
	})
	RegisterWindowEvent(WindowDestroy{}, func(reservedWord1, reservedWord2 uintptr) WindowEvent {
		if reservedWord1 != 0 || reservedWord2 != 0 {
			panic("unexpected event")
		}
		return WindowDestroy{}
	})
	RegisterWindowEvent(WindowKeyPress{}, func(keyWord, pressWord uintptr) WindowEvent {
		word := uint32(pressWord)
		event := WindowKeyPress{Key: keybind.Key(keyWord), Pressed: word >= KeyPressWord}
		if word != KeyPressWord && word != KeyReleaseWord {
			event.rawPressWord = word
			event.hasRawPressWord = true
		}
		return event
	})
	RegisterWindowEvent(WindowNewChild{}, func(childIDWord, reservedWord uintptr) WindowEvent {
		if reservedWord != 0 {
			panic("unexpected event")
		}
		return WindowNewChild{ID: uint(childIDWord)}
	})
	RegisterWindowEvent(WindowFocusLost, func(focusedWord, _ uintptr) WindowEvent {
		return WindowFocus(uint32(focusedWord))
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
	if pointer, ok := r.(windowPointerResp); ok {
		return pointer.address
	}
	return alloc.PointerFromNativeWord(r.EventRespC())
}

type WindowEvent interface {
	EventCode() int
	// EventArgsC returns the two payload words in the order used by the
	// GAME.EXE window dispatchers at PE32 file offsets 0x06B490 and 0x06B4C0.
	EventArgsC() (eventDataWord, eventValueWord uintptr)
}

var winEventTypes = make(map[int]windowEventDecoder)

type WindowEventTypeFunc func(eventDataWord, eventValueWord uintptr) WindowEvent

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
		words: func(eventDataWord, eventValueWord uintptr) WindowEvent {
			return decode(alloc.PointerFromNativeWord(eventDataWord), eventValueWord)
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
func AsWindowPointerEvent(ev int, eventDataPointer unsafe.Pointer, eventValueWord uintptr) WindowEvent {
	decoder := winEventTypes[ev]
	if decoder.pointer != nil {
		return decoder.pointer(eventDataPointer, eventValueWord)
	}
	if decoder.words != nil {
		return decoder.words(uintptr(eventDataPointer), eventValueWord)
	}
	return &windowPointerEvent{event: ev, pointer: eventDataPointer, word: eventValueWord}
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

func AsWindowEvent(ev int, eventDataWord, eventValueWord uintptr) WindowEvent {
	if fnc := winEventTypes[ev].words; fnc != nil {
		return fnc(eventDataWord, eventValueWord)
	}
	if (ev >= int(input.NOX_MOUSE_LEFT_DOWN) && ev <= int(input.NOX_MOUSE_MIDDLE_PRESSED)) ||
		ev == int(input.NOX_MOUSE_WHEEL_UP) || ev == int(input.NOX_MOUSE_WHEEL_DOWN) {
		if eventValueWord != 0 {
			panic("unexpected event")
		}
		sx := uint16(eventDataWord >> 0)
		sy := uint16(eventDataWord >> 16)
		pos := image.Point{X: int(sx), Y: int(sy)}
		return &WindowMouseState{State: input.MouseStateCode(ev), Pos: pos}
	}
	switch ev {
	case EventMouseEnter, EventMouseLeave:
		sx := uint16(eventDataWord >> 0)
		sy := uint16(eventDataWord >> 16)
		pos := image.Point{X: int(sx), Y: int(sy)}
		return &WindowMouseEnterLeave{Event: ev, Pos: pos}
	}
	return &RawEvent{Event: ev, Arg1: eventDataWord, Arg2: eventValueWord}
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

// GAME.EXE 0046C272 supplies two zero argument words. The window is the receiver.
func (WindowDestroy) EventArgsC() (uintptr, uintptr) { return 0, 0 }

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

var _ WindowEvent = &WindowMouseEnterLeave{}

type WindowMouseEnterLeave struct {
	Event int
	Pos   image.Point
}

func (ev *WindowMouseEnterLeave) EventCode() int { return ev.Event }
func (ev *WindowMouseEnterLeave) EventArgsC() (uintptr, uintptr) {
	sx := uint16(ev.Pos.X)
	sy := uint16(ev.Pos.Y)
	spos := uintptr(uint32(sx) | (uint32(sy) << 16))
	return spos, 0
}

var _ WindowEvent = WindowKeyPress{}

type WindowKeyPress struct {
	Key               keybind.Key
	Pressed           bool
	IMEConfirmRelease bool // Seat metadata, outside the legacy input words.

	// Some original widgets compare the incoming DWORD directly.
	rawPressWord    uint32
	hasRawPressWord bool
}

const (
	KeyReleaseWord = 1
	KeyPressWord   = 2
)

func (WindowKeyPress) EventCode() int { return EventKeyPress }
func (ev WindowKeyPress) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.Key), uintptr(ev.pressWord())
}

func (ev WindowKeyPress) pressWord() uint32 {
	if ev.hasRawPressWord {
		return ev.rawPressWord
	}
	if ev.Pressed {
		return KeyPressWord
	}
	return KeyReleaseWord
}

var _ WindowEvent = WindowNewChild{}

type WindowNewChild struct {
	ID uint
}

func (WindowNewChild) EventCode() int { return 22 }
func (ev WindowNewChild) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.ID), 0
}

var _ WindowEvent = WindowFocusLost

// WindowFocus carries the original focus word. A nonzero word denotes focus.
type WindowFocus uint32

const (
	WindowFocusLost   WindowFocus = 0
	WindowFocusGained WindowFocus = 1
)

func (WindowFocus) EventCode() int                    { return EventWindowFocus }
func (ev WindowFocus) Focused() bool                  { return ev != WindowFocusLost }
func (ev WindowFocus) EventArgsC() (uintptr, uintptr) { return uintptr(ev), 0 }

type WindowEventResp interface {
	EventRespC() uintptr
}

var _ WindowEventResp = RawEventResp(0)

type RawEventResp uintptr

func (r RawEventResp) EventRespC() uintptr {
	return uintptr(r)
}

type windowPointerResp struct {
	address unsafe.Pointer
}

func (r windowPointerResp) EventRespC() uintptr {
	return uintptr(r.address)
}
