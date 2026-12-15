package sdl

import (
	"image"
	"testing"

	"github.com/opennox/libs/client/seat"
)

func TestResizeScreenCancelsDeferredResize(t *testing.T) {
	for _, mode := range []seat.ScreenMode{seat.Windowed, seat.Fullscreen, seat.Borderless} {
		win := Window{requestedMode: mode, pendingLogicalSize: image.Pt(800, 600)}
		win.ResizeScreen(image.Point{})
		if win.pendingLogicalSize != (image.Point{}) {
			t.Errorf("screen mode %d retained pending resize %v", mode, win.pendingLogicalSize)
		}
	}
}
