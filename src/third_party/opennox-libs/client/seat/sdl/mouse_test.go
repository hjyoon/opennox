package sdl

import (
	"image"
	"reflect"
	"testing"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/client/seat/internal/sdlapi"
)

func TestMouseButtonPosition(t *testing.T) {
	for _, tc := range []struct {
		name     string
		relative bool
		pos      image.Point
	}{
		{name: "windowed", pos: image.Pt(224, 455)},
		{name: "window origin"},
		{name: "relative", relative: true, pos: image.Pt(224, 455)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			win := &Window{rel: tc.relative}
			var inputs []seat.InputEvent
			win.OnInput(func(ev seat.InputEvent) { inputs = append(inputs, ev) })
			win.processMouseButtonEvent(&sdlapi.MouseButtonEvent{
				Button: sdlapi.BUTTON_LEFT, State: sdlapi.PRESSED, X: int32(tc.pos.X), Y: int32(tc.pos.Y),
			})
			want := []seat.InputEvent{&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true}}
			if !tc.relative {
				want = append([]seat.InputEvent{&seat.MouseMoveEvent{Pos: tc.pos}}, want...)
			}
			if !reflect.DeepEqual(inputs, want) {
				t.Fatalf("mouse button emitted %v, want %v", inputs, want)
			}
		})
	}
}
