package sdlapi

import (
	"bytes"
	"unsafe"
)

type QuitEvent struct{ Type, Timestamp uint32 }

type WindowEvent struct {
	Type, Timestamp, WindowID uint32
	Event                     uint8
	_                         [3]byte
	Data1, Data2              int32
}

type Keysym struct {
	Scancode, Sym int32
	Mod           uint16
	_             [2]byte
	Unused        uint32
}

type KeyboardEvent struct {
	Type, Timestamp, WindowID uint32
	State, Repeat             uint8
	_                         [2]byte
	Keysym                    Keysym
}

type TextEditingEvent struct {
	Type, Timestamp, WindowID uint32
	Text                      [32]byte
	Start, Length             int32
}

func (e TextEditingEvent) GetText() string { return string(bytesCutNUL(e.Text[:])) }

type TextInputEvent struct {
	Type, Timestamp, WindowID uint32
	Text                      [32]byte
}

func (e TextInputEvent) GetText() string { return string(bytesCutNUL(e.Text[:])) }

type MouseMotionEvent struct {
	Type, Timestamp, WindowID, Which, State uint32
	X, Y, XRel, YRel                        int32
}

type MouseButtonEvent struct {
	Type, Timestamp, WindowID, Which uint32
	Button, State, Clicks            uint8
	_                                uint8
	X, Y                             int32
}

type MouseWheelEvent struct {
	Type, Timestamp, WindowID, Which uint32
	X, Y                             int32
	Direction                        uint32
	PreciseX, PreciseY               float32
	MouseX, MouseY                   int32
}

type ControllerAxisEvent struct {
	Type, Timestamp uint32
	Which           int32
	Axis            uint8
	_               [3]byte
	Value           int16
	_               [2]byte
}

func (e ControllerAxisEvent) GetType() uint32 { return e.Type }

type ControllerButtonEvent struct {
	Type, Timestamp uint32
	Which           int32
	Button, State   uint8
	_               [2]byte
}

func (e ControllerButtonEvent) GetType() uint32 { return e.Type }

type ControllerDeviceEvent struct {
	Type, Timestamp uint32
	Which           int32
}

func (e ControllerDeviceEvent) GetType() uint32 { return e.Type }

type dropEvent struct {
	Type, Timestamp uint32
	File            unsafe.Pointer
	WindowID        uint32
}

type textEditingExtEvent struct {
	Type, Timestamp, WindowID uint32
	Text                      unsafe.Pointer
	Start, Length             int32
}

// HasQueuedMouseButtons checks the SDL queue without pumping native events.
func HasQueuedMouseButtons() bool {
	return sdl.HasEvents(MOUSEBUTTONDOWN, MOUSEBUTTONUP) != 0
}

func PollEvent() any {
	// SDL2 writes a 56-byte union. Align it for the native uint64 fields and
	// pointers even on 32-bit Go targets.
	var storage [63]byte
	p := unsafe.Pointer(&storage[0])
	p = unsafe.Add(p, -uintptr(p)&7)
	for sdl.PollEvent(p) != 0 {
		switch *(*uint32)(p) {
		case WINDOWEVENT:
			return *(*WindowEvent)(p)
		case KEYDOWN, KEYUP:
			return *(*KeyboardEvent)(p)
		case TEXTEDITING:
			return *(*TextEditingEvent)(p)
		case TEXTINPUT:
			return *(*TextInputEvent)(p)
		case MOUSEMOTION:
			return *(*MouseMotionEvent)(p)
		case MOUSEBUTTONDOWN, MOUSEBUTTONUP:
			return *(*MouseButtonEvent)(p)
		case MOUSEWHEEL:
			return *(*MouseWheelEvent)(p)
		case CONTROLLERAXISMOTION:
			return *(*ControllerAxisEvent)(p)
		case CONTROLLERBUTTONDOWN, CONTROLLERBUTTONUP:
			return *(*ControllerButtonEvent)(p)
		case CONTROLLERDEVICEADDED, CONTROLLERDEVICEREMOVED, CONTROLLERDEVICEREMAPPED:
			return *(*ControllerDeviceEvent)(p)
		case QUIT:
			return *(*QuitEvent)(p)
		case DROPFILE, DROPTEXT, DROPBEGIN, DROPCOMPLETE:
			if payload := (*dropEvent)(p).File; payload != nil {
				sdl.Free(payload)
			}
		case TEXTEDITING_EXT:
			if payload := (*textEditingExtEvent)(p).Text; payload != nil {
				sdl.Free(payload)
			}
		}
	}
	return nil
}

func bytesCutNUL(data []byte) []byte {
	if i := bytes.IndexByte(data, 0); i >= 0 {
		return data[:i]
	}
	return data
}

func StartTextInput()     { sdl.StartTextInput() }
func StopTextInput()      { sdl.StopTextInput() }
func PumpEvents()         { sdl.PumpEvents() }
func GetModState() uint16 { return uint16(sdl.GetModState()) }
func GetTicks() uint32    { return sdl.GetTicks() }

func GetClipboardText() (string, error) {
	p := sdl.GetClipboardText()
	if p == nil {
		return "", lastError()
	}
	defer sdl.Free(unsafe.Pointer(p))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n)), nil
}
