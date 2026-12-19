package sdl

import (
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	sdl "github.com/opennox/libs/client/seat/internal/sdlapi"
)

func TestCapsLockSendsOnlyPhysicalKeyTransitions(t *testing.T) {
	const capsLockScanCode = 57
	win := &Window{}
	var events []seat.KeyboardEvent
	win.OnInput(func(ev seat.InputEvent) {
		events = append(events, *ev.(*seat.KeyboardEvent))
	})
	ev := sdl.KeyboardEvent{
		State:  sdl.PRESSED,
		Keysym: sdl.Keysym{Scancode: capsLockScanCode},
	}
	win.processKeyboardEvent(&ev)
	ev.Repeat = 1
	win.processKeyboardEvent(&ev)
	ev.Repeat, ev.State = 0, 0
	win.processKeyboardEvent(&ev)

	want := []seat.KeyboardEvent{
		{Key: keybind.KeyCaps, Pressed: true},
		{Key: keybind.KeyCaps, Pressed: false},
	}
	if !slices.Equal(events, want) {
		t.Fatalf("Caps Lock key events = %+v, want %+v", events, want)
	}
}
