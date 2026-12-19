package gui

import (
	"slices"
	"testing"
)

func TestCaptureSlotAcceptsOriginalEmptyRequest_46ADC0(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 30, 30, nil)
	if result := g.CaptureWindow_46ADC0(nil); result != 0 || g.Captured() != nil {
		t.Fatalf("empty capture: result=%d owner=%p", result, g.Captured())
	}
	if !win.Capture(true) {
		t.Fatal("valid window did not capture")
	}
	if result := g.CaptureWindow_46ADC0(nil); result != -4 || g.Captured() != win {
		t.Fatalf("occupied capture: result=%d owner=%p", result, g.Captured())
	}
	if !win.Capture(false) || g.Captured() != nil {
		t.Fatal("capture owner did not release the slot")
	}
}

func TestDestroyWindowDeliversOriginalLifecycleMessages_46C200(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	var calls []string
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 30, 30, func(win *Window, event WindowEvent) WindowEventResp {
		switch event := event.(type) {
		case WindowFocus:
			if event.Focused() {
				return RawEventResp(1)
			}
			calls = append(calls, "focus lost")
			if !win.Flags.Has(StatusDestroyed) || g.Captured() != nil || g.Focused() != win ||
				g.stack == nil || g.stack.Win != win || g.HoveredWindow != win || g.LeftButtonWindow != win {
				t.Error("input reference order differs during focus loss")
			}
		case WindowDestroy:
			calls = append(calls, "window destroy")
			a, b := event.EventArgsC()
			if event.Targ != win || a != 0 || b != 0 || !g.OwnsWindow(win) {
				t.Error("destroy notification lost its receiver, zero words, or owned storage")
			}
			if g.Captured() != nil || g.Focused() != nil || g.stack != nil ||
				g.HoveredWindow != nil || g.LeftButtonWindow != nil {
				t.Error("input references survived until window destroy")
			}
		}
		return nil
	})
	g.Focus(win)
	if g.Focused() != win || !win.Capture(true) || g.stackPush(win) != 0 {
		t.Fatal("could not establish focus, capture, and modal ownership")
	}
	g.HoveredWindow, g.LeftButtonWindow = win, win
	win.AddCleanup(func() { calls = append(calls, "Go cleanup") })
	win.Destroy()
	win.Destroy()
	if !slices.Equal(calls, []string{"focus lost"}) {
		t.Fatalf("logical destruction calls = %v", calls)
	}
	if resp := win.DispatchWindowMessage(WindowFocusGained); resp != nil {
		t.Fatal("a destroyed window accepted an ordinary focus message")
	}
	g.FreeDestroyed()
	g.FreeDestroyed()
	if !slices.Equal(calls, []string{"focus lost", "window destroy", "Go cleanup"}) || g.OwnsWindow(win) {
		t.Fatalf("window destruction and recycling calls = %v", calls)
	}
}

func TestLifecycleMessageDefersReentrantDestroyAll(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	other := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 30, 30, nil)
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 30, 30, func(win *Window, event WindowEvent) WindowEventResp {
		if _, ok := event.(WindowDestroy); ok {
			g.DestroyAll()
			if !g.OwnsWindow(win) || !g.OwnsWindow(other) {
				t.Error("nested destroy recycled windows while a callback was active")
			}
		}
		return nil
	})
	win.Destroy()
	g.FreeDestroyed()
	if g.OwnsWindow(win) || g.OwnsWindow(other) {
		t.Fatal("deferred destroy did not release all windows")
	}
}
