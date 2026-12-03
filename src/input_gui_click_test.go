package opennox

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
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
	c.processInput()
	if activations != 1 {
		t.Fatalf("a complete tap delivered %d GUI activations in the first frame, want 1", activations)
	}
	if got := inp.GetMouseState(seat.MouseButtonRight); got != input.NOX_MOUSE_RIGHT_DOWN {
		t.Fatalf("independent right press state = %v, want right down", got)
	}
	c.processInput()
	if pos := inp.GetMousePos(); activations != 1 || pos != (image.Pt(20, 40)) {
		t.Fatalf("following frame has %d activations and position %v", activations, pos)
	}
}
