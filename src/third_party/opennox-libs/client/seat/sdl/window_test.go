package sdl

import (
	"image"
	"testing"

	"github.com/opennox/libs/client/seat"
)

func TestResizeScreenCancelsDeferredResize(t *testing.T) {
	for _, mode := range []seat.ScreenMode{seat.Windowed, seat.Fullscreen, seat.Borderless} {
		win := Window{mode: mode, pendingSize: image.Pt(800, 600)}
		win.ResizeScreen(image.Point{})
		if win.pendingSize != (image.Point{}) {
			t.Errorf("screen mode %d retained pending resize %v", mode, win.pendingSize)
		}
	}
}
