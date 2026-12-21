package sdl

import (
	"image"
	"strings"
	"time"

	"github.com/opennox/libs/client/keybind"
	sdl "github.com/opennox/libs/client/seat/internal/sdlapi"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/types"
)

func (win *Window) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig {
	oldCfg := win.onInput
	win.onInput = cfg
	return oldCfg
}

func (win *Window) OnInput(fnc func(ev seat.InputEvent)) {
	win.onInput = append(win.onInput, fnc)
}

// CapsLockActive reports the current platform Caps Lock state.
func (win *Window) CapsLockActive() bool {
	return sdl.GetModState()&sdl.KMOD_CAPS != 0
}

// ShiftHeld updates the platform keyboard state ahead of movie playback.
func (win *Window) ShiftHeld() bool {
	sdl.PumpEvents()
	return sdl.GetModState()&sdl.KMOD_SHIFT != 0
}

// EnableMouseTiming attaches the SDL timestamp to mouse button events.
func (win *Window) EnableMouseTiming() {
	win.mouseTiming = true
}

func (win *Window) SetTextInput(enable bool) {
	if win.textInp == enable {
		return
	}
	win.textInp = enable
	if enable {
		sdl.StartTextInput()
	} else {
		sdl.StopTextInput()
	}
}

func (win *Window) InputTick() {
	trace := win.nativeMouseTrace
	if trace != nil {
		trace.begin(sdl.HasQueuedMouseButtons())
	}
	for {
		switch ev := sdl.PollEvent().(type) {
		case nil:
			if trace != nil {
				trace.finish()
			}
			// SDL has processed any window-manager state changes in this batch.
			win.applyWindowedChanges()
			return
		case sdl.TextEditingEvent:
			win.processTextEditingEvent(&ev)
		case sdl.TextInputEvent:
			win.processTextInputEvent(&ev)
		case sdl.KeyboardEvent:
			win.processKeyboardEvent(&ev)
		case sdl.MouseButtonEvent:
			win.processMouseButtonEvent(&ev)
		case sdl.MouseMotionEvent:
			win.processMotionEvent(&ev)
		case sdl.MouseWheelEvent:
			win.processWheelEvent(&ev)
		case sdl.ControllerAxisEvent:
			if debugGpad {
				win.log.Debug("SDL_CONTROLLERAXISMOTION",
					"ev", ev.GetType(), "dev", ev.Which, "axis", ev.Axis, "val", ev.Value)
			}
			win.processGamepadAxisEvent(&ev)
		case sdl.ControllerButtonEvent:
			if debugGpad {
				win.log.Debug("SDL_CONTROLLERBUTTON",
					"ev", ev.GetType(), "dev", ev.Which, "btn", ev.Button, "state", ev.State)
			}
			win.processGamepadButtonEvent(&ev)
		case *sdl.ControllerDeviceEvent:
			switch ev.GetType() {
			case sdl.CONTROLLERDEVICEADDED:
				if debugGpad {
					win.log.Debug("SDL_CONTROLLERDEVICEADDED", "ev", ev.GetType(), "dev", ev.Which)
				}
				win.processGamepadDeviceEvent(ev)
			case sdl.CONTROLLERDEVICEREMOVED:
				if debugGpad {
					win.log.Debug("SDL_CONTROLLERDEVICEREMOVED", "ev", ev.GetType(), "dev", ev.Which)
				}
				win.processGamepadDeviceEvent(ev)
			case sdl.CONTROLLERDEVICEREMAPPED:
				if debugGpad {
					win.log.Debug("SDL_CONTROLLERDEVICEREMAPPED", "ev", ev.GetType())
				}
			}
		case sdl.WindowEvent:
			win.processWindowEvent(&ev)
		case sdl.QuitEvent:
			win.processQuitEvent(&ev)
		}
		// TODO: touch events for WASM
	}
}

func (win *Window) inputEvent(ev seat.InputEvent) {
	for _, fnc := range win.onInput {
		fnc(ev)
	}
}

func (win *Window) processQuitEvent(ev *sdl.QuitEvent) {
	win.inputEvent(seat.WindowClosed)
}

func (win *Window) processWindowEvent(ev *sdl.WindowEvent) {
	if win.win == nil {
		return
	}
	id, err := win.win.GetID()
	if err != nil || ev.WindowID != id {
		return
	}
	switch ev.Event {
	case sdl.WINDOWEVENT_RESIZED, sdl.WINDOWEVENT_SIZE_CHANGED,
		sdl.WINDOWEVENT_RESTORED, sdl.WINDOWEVENT_DISPLAY_CHANGED:
		win.notifyScreenResize()
	case sdl.WINDOWEVENT_FOCUS_LOST:
		win.inputEvent(seat.WindowUnfocused)
	case sdl.WINDOWEVENT_FOCUS_GAINED:
		win.inputEvent(seat.WindowFocused)
	}
}

func (win *Window) processTextEditingEvent(ev *sdl.TextEditingEvent) {
	win.inputEvent(&seat.TextEditEvent{
		Text: ev.GetText(),
	})
}

func (win *Window) processTextInputEvent(ev *sdl.TextInputEvent) {
	text := ev.GetText()
	if sdl.GetModState()&sdl.KMOD_CTRL != 0 && len(text) == 1 && strings.ToLower(text) == "v" {
		return // ignore "V" from Ctrl-V
	}
	win.inputEvent(&seat.TextInputEvent{
		Text: text,
	})
}

func (win *Window) processKeyboardEvent(ev *sdl.KeyboardEvent) {
	if win.textInp && ev.State == sdl.PRESSED && sdl.GetModState()&sdl.KMOD_CTRL != 0 && ev.Keysym.Scancode == sdl.SCANCODE_V {
		text, err := sdl.GetClipboardText()
		if err != nil {
			win.log.Error("cannot get clipboard text", "err", err)
			return
		}
		win.inputEvent(&seat.TextInputEvent{
			Text: text,
		})
		return
	}
	code := int(ev.Keysym.Scancode)
	if code < 0 || code >= len(scanCodeToKeyNum) {
		return
	}
	key := scanCodeToKeyNum[code]
	// Zero terminates the game's keyboard batch; an unmapped SDL key must
	// not insert that sentinel ahead of later presses or releases.
	if key == 0 {
		return
	}
	// Caps Lock is based on physical transitions in the original DirectInput poll.
	if key == keybind.KeyCaps && ev.Repeat != 0 {
		return
	}
	win.inputEvent(&seat.KeyboardEvent{
		Key:     key,
		Pressed: ev.State == sdl.PRESSED,
	})
}

func (win *Window) processMouseButtonEvent(ev *sdl.MouseButtonEvent) {
	var button seat.MouseButton
	switch ev.Button {
	case sdl.BUTTON_LEFT:
		button = seat.MouseButtonLeft
	case sdl.BUTTON_RIGHT:
		button = seat.MouseButtonRight
	case sdl.BUTTON_MIDDLE:
		button = seat.MouseButtonMiddle
	default:
		return
	}
	// A click can be the first event at this location after reporting stale
	// pointer motion or regaining window focus. Keep the virtual cursor in
	// relative mode, where SDL's button coordinates are not the game cursor.
	if !win.rel {
		win.inputEvent(&seat.MouseMoveEvent{Pos: image.Pt(int(ev.X), int(ev.Y))})
	}
	buttonEvent := seat.MouseButtonEvent{
		Button:    button,
		Pressed:   ev.State == sdl.PRESSED,
		Timestamp: win.mouseEventTime(ev.Timestamp),
	}
	if trace := win.nativeMouseTrace; trace != nil {
		buttonEvent.NativeTiming = trace.sdlEvent(button, buttonEvent.Pressed)
	}
	win.inputEvent(&buttonEvent)
}

func (win *Window) WarpMouse(pos image.Point) {
	if win.win != nil && !win.rel {
		win.win.WarpMouse(int32(pos.X), int32(pos.Y))
	}
}

func (win *Window) processMotionEvent(ev *sdl.MouseMotionEvent) {
	win.inputEvent(&seat.MouseMoveEvent{
		Relative:  win.rel,
		Pos:       image.Point{X: int(ev.X), Y: int(ev.Y)},
		Rel:       types.Pointf{X: float32(ev.XRel), Y: float32(ev.YRel)},
		Timestamp: win.mouseEventTime(ev.Timestamp),
	})
}

func (win *Window) mouseEventTime(timestamp uint32) time.Time {
	if !win.mouseTiming || timestamp == 0 {
		return time.Time{}
	}
	// SDL2 timestamps and GetTicks share the same wrapping millisecond clock.
	now := time.Now()
	if age := int32(sdl.GetTicks() - timestamp); age >= 0 {
		return now.Add(-time.Duration(age) * time.Millisecond)
	}
	return time.Time{}
}

func (win *Window) processWheelEvent(ev *sdl.MouseWheelEvent) {
	win.inputEvent(&seat.MouseWheelEvent{
		Wheel:    int(ev.Y),
		PreciseY: float64(ev.PreciseY),
	})
}

func (win *Window) processGamepadButtonEvent(ev *sdl.ControllerButtonEvent) {
	// TODO: handle gamepads (again)
}

func (win *Window) processGamepadAxisEvent(ev *sdl.ControllerAxisEvent) {
	// TODO: handle gamepads (again)
}

func (win *Window) processGamepadDeviceEvent(ev *sdl.ControllerDeviceEvent) {
	// TODO: handle gamepads (again)
}
