//go:build !cgo && opennox_sdl_purego_test

package sdl

import (
	"runtime"
	"slices"
	"testing"

	"github.com/opennox/libs/client/seat"
	sdl "github.com/opennox/libs/client/seat/internal/sdlapi"
)

// Run with -tags=opennox_sdl_purego_test on a host with the SDL2 runtime.
// A dummy video driver keeps the window and IME test off the desktop.
func TestSDLWindowFocusAndComposition(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	t.Setenv("SDL_VIDEO_DRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Fatal(err)
	}
	defer sdl.Quit()
	const windowHidden = 0x8
	native, err := sdl.CreateWindow("OpenNox input", 0, 0, 800, 600, windowHidden)
	if err != nil {
		t.Fatal(err)
	}
	defer native.Destroy()
	id, err := native.GetID()
	if err != nil {
		t.Fatal(err)
	}
	win := &Window{win: native}
	var focus []seat.WindowEvent
	var pending, commits []string
	win.OnInput(func(event seat.InputEvent) {
		switch ev := event.(type) {
		case seat.WindowEvent:
			focus = append(focus, ev)
		case *seat.TextEditEvent:
			pending = append(pending, ev.Text)
		case *seat.TextInputEvent:
			commits = append(commits, ev.Text)
		}
	})
	win.processWindowEvent(&sdl.WindowEvent{WindowID: id + 1, Event: sdl.WINDOWEVENT_FOCUS_GAINED})
	win.processWindowEvent(&sdl.WindowEvent{WindowID: id, Event: sdl.WINDOWEVENT_FOCUS_LOST})
	win.processWindowEvent(&sdl.WindowEvent{WindowID: id, Event: sdl.WINDOWEVENT_FOCUS_GAINED})
	if w, h := native.GetSize(); w != 800 || h != 600 || !slices.Equal(focus, []seat.WindowEvent{seat.WindowUnfocused, seat.WindowFocused}) {
		t.Fatalf("size %d x %d, focus %v", w, h, focus)
	}
	win.SetTextInput(true)
	edit := sdl.TextEditingEvent{WindowID: id}
	copy(edit.Text[:], "하")
	win.processTextEditingEvent(&edit)
	want := []string{"한", "한글", "A한글B"}
	for _, committed := range want {
		ev := sdl.TextInputEvent{WindowID: id}
		copy(ev.Text[:], committed+"\x00tail")
		win.processTextInputEvent(&ev)
	}
	win.SetTextInput(false)
	if win.textInp || !slices.Equal(pending, []string{"하"}) || !slices.Equal(commits, want) {
		t.Fatalf("pending %q, committed %q", pending, commits)
	}
}
