//go:build !cgo && opennox_sdl_purego_test

package sdl

import (
	"image"
	"log/slog"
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

func TestSDLWindowRestoresDeferredGameSize(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	t.Setenv("SDL_VIDEO_DRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Fatal(err)
	}
	defer sdl.Quit()
	native, err := sdl.CreateWindow("OpenNox resize", 0, 0, 640, 480, sdl.WINDOW_RESIZABLE)
	if err != nil {
		t.Fatal(err)
	}
	defer native.Destroy()
	w := &Window{win: native, log: slog.Default(), requestedMode: seat.Windowed}
	w.SetWindowResizable(true)
	if w.LogicalSize() != image.Pt(640, 480) || native.GetFlags()&sdl.WINDOW_RESIZABLE == 0 {
		t.Fatalf("initial menu window is %v with flags %#x, want 640×480 and resizable", w.LogicalSize(), native.GetFlags())
	}
	w.InputTick()
	if err := native.SetFullscreen(sdl.WINDOW_FULLSCREEN_DESKTOP); err != nil {
		t.Fatal(err)
	}
	w.InputTick()
	full := w.LogicalSize()
	if native.GetFlags()&sdl.WINDOW_FULLSCREEN == 0 {
		t.Fatal("the SDL window did not enter fullscreen")
	}
	// The window manager may report fullscreen before the application does.
	game := image.Pt(800, 600)
	w.ResizeScreen(image.Pt(720, 540))
	w.ResizeScreen(game)
	w.InputTick()
	if w.LogicalSize() != full || w.pendingLogicalSize != game {
		t.Fatalf("fullscreen size = %v, pending = %v; want %v and %v", w.LogicalSize(), w.pendingLogicalSize, full, game)
	}
	if err := native.SetFullscreen(0); err != nil {
		t.Fatal(err)
	}
	native.SetSize(640, 480)
	w.InputTick()
	if w.LogicalSize() != game || w.pendingLogicalSize != (image.Point{}) {
		t.Fatalf("restored size = %v, pending = %v; want %v and no pending resize", w.LogicalSize(), w.pendingLogicalSize, game)
	}
	manual := image.Pt(900, 650)
	native.SetSize(int32(manual.X), int32(manual.Y))
	w.InputTick()
	if w.LogicalSize() != manual {
		t.Fatalf("manual size = %v, want %v", w.LogicalSize(), manual)
	}
}
