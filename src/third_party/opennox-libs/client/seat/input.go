package seat

import (
	"image"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/types"
)

type InputConfig []func(ev InputEvent)

type Input interface {
	// InputTick runs input event processing, triggering all relevant callback functions.
	InputTick()
	// ReplaceInputs replaces all inputs by a provided configuration, and returns the previous configuration.
	ReplaceInputs(InputConfig) InputConfig
	// OnInput adds a handler function that will be called on each input event.
	OnInput(fnc func(ev InputEvent))
	// SetTextInput enables or disables text input mode.
	SetTextInput(enable bool)
}

// MouseWarper synchronizes the native cursor in absolute mouse mode.
type MouseWarper interface {
	// WarpMouse moves the cursor to a position in logical window coordinates.
	WarpMouse(pos image.Point)
}

type InputEvent interface {
	isInputEvent()
}

type MouseButton int

const (
	MouseButtonLeft = MouseButton(iota)
	MouseButtonRight
	MouseButtonMiddle
)

var _ InputEvent = &MouseMoveEvent{}

type MouseMoveEvent struct {
	Relative bool
	Pos      image.Point
	Rel      types.Pointf
	// Timestamp is the seat's event time, when available for input diagnostics.
	Timestamp time.Time
}

func (e *MouseMoveEvent) isInputEvent() {}

var _ InputEvent = &MouseButtonEvent{}

type MouseButtonEvent struct {
	Button  MouseButton
	Pressed bool
	// Timestamp is the seat's event time, when available for input diagnostics.
	Timestamp time.Time
	// NativeTiming is set only while native diagnostics are enabled.
	NativeTiming *NativeMouseTiming
}

// NativeMouseTiming pairs one seat event with a native sample. The seat
// resolves the association after the poll, once the entire batch is known.
type NativeMouseTiming struct {
	// Resolve receives zero times when the seat cannot match the event.
	Resolve func(eventAt, dispatchAt time.Time)
}

func (e *MouseButtonEvent) isInputEvent() {}

var _ InputEvent = &MouseWheelEvent{}

type MouseWheelEvent struct {
	Wheel    int
	PreciseY float64 // Vertical detents before rounding, when supplied by the seat.
}

func (e *MouseWheelEvent) isInputEvent() {}

const (
	WindowClosed = WindowEvent(iota)
	WindowFocused
	WindowUnfocused
)

var _ InputEvent = WindowEvent(0)

type WindowEvent int

func (e WindowEvent) isInputEvent() {}

var _ InputEvent = &TextEditEvent{}

type TextEditEvent struct {
	Text string
}

func (e *TextEditEvent) isInputEvent() {}

var _ InputEvent = &TextInputEvent{}

type TextInputEvent struct {
	Text string
}

func (e *TextInputEvent) isInputEvent() {}

var _ InputEvent = &KeyboardEvent{}

type KeyboardEvent struct {
	Key     keybind.Key
	Pressed bool
}

func (e *KeyboardEvent) isInputEvent() {}
