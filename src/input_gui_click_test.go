package opennox

import (
	"image"
	"log/slog"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMenuClickCompletesInTheFrameThatPollsBothEdges(t *testing.T) {
	for _, tc := range []struct {
		name     string
		captured bool
	}{
		{name: "ordinary window"},
		{name: "captured window", captured: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testMenuClick(t, tc.captured)
		})
	}
}

func TestClientFrameDispatchesInputAfterSuccessfulTick_43E32A(t *testing.T) {
	if isDedicatedServer {
		t.Skip("requires client input and drawing")
	}
	for _, tc := range []struct {
		name           string
		tickOK, drawOK bool
		replaceDraw    bool
		order          []string
	}{
		{name: "tick stops", order: []string{"platform", "tick"}},
		{name: "draw stops", tickOK: true, order: []string{"platform", "tick", "mouse", "key", "draw"}},
		{name: "service stops", tickOK: true, drawOK: true, order: []string{"platform", "tick", "mouse", "key", "draw", "service"}},
		{name: "tick replaces the draw callback", tickOK: true, replaceDraw: true, order: []string{"platform", "tick", "mouse", "key", "replacement", "service"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gameFlags noxflags.GameFlagState
			var settingsDirty int32
			t.Cleanup(noxflags.BindGameFlagState(&gameFlags, &settingsDirty))
			oldStarted, oldHook := initialGameplayStateSwitched_611CE0, mainloopHook
			initialGameplayStateSwitched_611CE0, mainloopHook = true, nil
			t.Cleanup(func() {
				initialGameplayStateSwitched_611CE0, mainloopHook = oldStarted, oldHook
			})
			world := &Server{Server: server.New(nil, nil, strman.New())}
			t.Cleanup(world.Server.Close)
			size := image.Pt(640, 480)
			screen := seatheadless.New(size)
			t.Cleanup(func() { _ = screen.Close() })
			inp := input.New(slog.Default(), screen, false, 0)
			inp.SetDrawWinSize(size)
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			c := &Client{Client: &client.Client{GUI: g, Inp: inp}, srv: world}
			var order []string
			screen.OnInput(func(ev seat.InputEvent) {
				if _, ok := ev.(*seat.KeyboardEvent); ok {
					order = append(order, "platform")
				}
			})
			win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if ev == gui.WindowFocusGained {
					return gui.RawEventResp(1)
				}
				return nil
			})
			win.SetInputProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				switch ev := ev.(type) {
				case *gui.WindowMouseState:
					if ev.State != input.NOX_MOUSE_LEFT_DOWN {
						return nil
					}
					order = append(order, "mouse")
				case gui.WindowKeyPress:
					order = append(order, "key")
				default:
					return nil
				}
				if !c.frameCallbackActive_699144 {
					t.Error("GUI input dispatched outside the active client frame")
				}
				return gui.RawEventResp(1)
			})
			g.Focus(win)
			world.SetGameTickHandler_43DDF0(func() bool {
				order = append(order, "tick")
				if seq := inp.CurrentSeq(); seq != 0 {
					t.Errorf("input advanced to tick %d before the server callback", seq)
				}
				if tc.replaceDraw {
					c.SetClientIdleDrawCallback_43DE20(func() bool {
						order = append(order, "replacement")
						return true
					})
				}
				return tc.tickOK
			})
			c.DrawFunc = func() bool {
				order = append(order, "draw")
				return tc.drawOK
			}
			world.SetMainLoopCallback_43DE40(func() bool {
				order = append(order, "service")
				return false
			})
			screen.QueueInput(
				&seat.MouseMoveEvent{Pos: image.Pt(20, 20)},
				&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
				&seat.KeyboardEvent{Key: keybind.KeyF9, Pressed: true},
			)
			if c.runClientFrame(nil) {
				t.Fatal("frame continued after its last callback returned false")
			}
			if !slices.Equal(order, tc.order) {
				t.Errorf("frame events = %v, want %v", order, tc.order)
			}
			if want := uint(bool2int(tc.tickOK)); inp.CurrentSeq() != want {
				t.Errorf("input tick after the frame = %d, want %d", inp.CurrentSeq(), want)
			}
		})
	}
}

func TestCursorMouseDispatchPreservesLiveCaptureBoundary_46B81F(t *testing.T) {
	for _, tc := range []struct {
		name          string
		capture       bool
		changeCapture bool
		consume       bool
	}{
		{name: "ordinary click reaches the first accepting parent", consume: true},
		{name: "captured click stops before the outer parent", capture: true},
		{name: "capture change is visible before visiting the next parent", capture: true, changeCapture: true, consume: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			size := image.Pt(640, 480)
			screen := seatheadless.New(size)
			t.Cleanup(func() { _ = screen.Close() })
			inp := input.New(slog.Default(), screen, false, 0)
			inp.SetDrawWinSize(size)
			mouse := image.Pt(20, 20)
			inp.ChangeMousePos(mouse, true)
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			c := &Client{Client: &client.Client{GUI: g, Inp: inp}}

			outer := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 160, 160, nil)
			capture := g.NewWindowRaw(outer, gui.StatusEnabled, 5, 5, 60, 60, nil)
			leaf := g.NewWindowRaw(capture, gui.StatusEnabled, 5, 5, 40, 40, nil)
			other := g.NewWindowRaw(nil, gui.StatusEnabled, 200, 200, 40, 40, nil)
			if tc.capture && !capture.Capture(true) {
				t.Fatal("set initial mouse capture")
			}
			var callbacks []*gui.Window
			for _, win := range []*gui.Window{leaf, capture, outer, other} {
				win.SetInputProc(func(window *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					click, ok := event.(*gui.WindowMouseState)
					if !ok || click.State != input.NOX_MOUSE_LEFT_DOWN {
						return nil
					}
					if click.Pos != mouse {
						t.Fatalf("click position = %v, want %v", click.Pos, mouse)
					}
					callbacks = append(callbacks, window)
					if tc.changeCapture && window == leaf {
						capture.Capture(false)
						if !other.Capture(true) {
							t.Fatal("change capture during the leaf callback")
						}
					}
					return gui.RawEventResp(bool2int(window == outer))
				})
			}
			states := [4]int{input.NOX_MOUSE_LEFT: int(input.NOX_MOUSE_LEFT_DOWN)}
			c.dispatchCursorInput(&states)

			wantCallbacks := []*gui.Window{leaf, capture}
			wantState := int(input.NOX_MOUSE_LEFT_DOWN)
			if tc.consume {
				wantCallbacks = append(wantCallbacks, outer)
				wantState = 0
			}
			var wantPressed *gui.Window
			if !tc.capture {
				wantPressed = outer
			}
			if !slices.Equal(callbacks, wantCallbacks) || states[input.NOX_MOUSE_LEFT] != wantState || g.LeftButtonWindow != wantPressed {
				t.Fatalf("callbacks = %p, state = %d, pressed = %p, want %p, %d, %p",
					callbacks, states[input.NOX_MOUSE_LEFT], g.LeftButtonWindow, wantCallbacks, wantState, wantPressed)
			}
		})
	}
}

func TestCursorTooltipKeepsFirstWindowCandidate(t *testing.T) {
	for _, layer := range []gui.StatusFlags{gui.StatusAbove, 0, gui.StatusBelow} {
		for _, mode := range []string{"static", "callback"} {
			t.Run(layer.String()+" overlay "+mode, func(t *testing.T) {
				dynamic := mode == "callback"
				size := image.Pt(640, 480)
				screen := seatheadless.New(size)
				t.Cleanup(func() { _ = screen.Close() })
				inp := input.New(slog.Default(), screen, false, 0)
				inp.SetDrawWinSize(size)
				g := gui.New(nil)
				t.Cleanup(g.DestroyAll)
				c := &Client{Client: &client.Client{GUI: g, Inp: inp}}

				previousTooltip := append(slices.Clone(legacy.CursorTooltipUTF16_6E0178()), 0)
				previousPlayState := nox_game_playState_811372
				nox_game_playState_811372 = 0
				t.Cleanup(func() {
					legacy.SetCursorTooltipUTF16_4776B0(&previousTooltip[0])
					nox_game_playState_811372 = previousPlayState
				})
				inputWindow := g.NewWindowRaw(nil, layer|gui.StatusEnabled, 50, 50, 150, 150, nil)
				inputWindow.DrawData().SetTooltip(nil, "Input window")
				tipWindow := g.NewWindowRaw(nil, layer, 50, 50, 150, 150, nil)
				want := [...]uint16{0xD83D, 'A', 0xCCB4, 0}
				mouse := image.Pt(60, 70)
				var callbackPosition uintptr
				if dynamic {
					tipWindow.SetTooltip(func(win *gui.Window, _ *gui.WindowData, packed uintptr) {
						if win != tipWindow {
							t.Fatalf("tooltip callback received window %p, want %p", win, tipWindow)
						}
						callbackPosition = packed
						legacy.SetCursorTooltipUTF16_4776B0(&want[0])
					})
				} else {
					tipWindow.DrawData().SetTooltipUTF16(nil, &want[0])
				}

				screen.QueueInput(&seat.MouseMoveEvent{Pos: mouse})
				for range 12 {
					inp.Tick()
					c.updateCursor_46B740()
				}
				if got := legacy.CursorTooltipUTF16_6E0178(); !slices.Equal(got, want[:len(want)-1]) {
					t.Fatalf("tooltip = %04x, want %04x", got, want[:len(want)-1])
				}
				if g.HoveredWindow != inputWindow {
					t.Fatalf("input window = %p, want %p", g.HoveredWindow, inputWindow)
				}
				if dynamic && callbackPosition != uintptr(mouse.X)|uintptr(mouse.Y)<<16 {
					t.Fatalf("packed pointer = %#x, want (%d,%d)", callbackPosition, mouse.X, mouse.Y)
				}
				tipWindow.Hide()
				inp.Tick()
				c.updateCursor_46B740()
				if got := string(utf16.Decode(legacy.CursorTooltipUTF16_6E0178())); got != "Input window" {
					t.Fatalf("tooltip after hiding overlay = %q, want %q", got, "Input window")
				}
			})
		}
	}
}

func testMenuClick(t *testing.T, captured bool) {
	t.Helper()
	size := image.Pt(640, 480)
	screen := seatheadless.New(size)
	t.Cleanup(func() { _ = screen.Close() })
	inp := input.New(slog.Default(), screen, false, 0)
	inp.SetDrawWinSize(size)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	activations := 0
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, size.X, size.Y, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev.EventCode() == 0x4007 {
			activations++
			return gui.RawEventResp(1)
		}
		return gui.RawEventResp(0)
	})
	draw := gui.WindowData{Style: gui.StylePushButton, Window: root}
	gui.NewButtonRaw(g, root, gui.StatusEnabled, 300, 270, 100, 30, &draw)
	if captured && !root.Capture(true) {
		t.Fatal("could not capture mouse input")
	}
	c := &Client{Client: &client.Client{GUI: g, Inp: inp}}
	screen.QueueInput(
		&seat.MouseMoveEvent{Pos: image.Pt(350, 285)},
		&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		&seat.MouseMoveEvent{Pos: image.Pt(20, 40)},
	)
	c.processMapDownloadInput_4AB610()
	if activations != 1 {
		t.Fatalf("a complete tap delivered %d GUI activations in the first frame, want 1", activations)
	}
	if got := inp.GetMouseState(seat.MouseButtonRight); got != input.NOX_MOUSE_RIGHT_DOWN {
		t.Fatalf("independent right press state = %v, want right down", got)
	}
	c.processMapDownloadInput_4AB610()
	if pos := inp.GetMousePos(); activations != 1 || pos != (image.Pt(20, 40)) {
		t.Fatalf("following frame has %d activations and position %v", activations, pos)
	}
}
