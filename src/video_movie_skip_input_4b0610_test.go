//go:build !server

package opennox

import (
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestGameMovieSkipInput_4B0610(t *testing.T) {
	escapeOnly := memmap.PtrUint32(0x5D4594, movieEscapeOnlyOffset_714A50)
	oldMode, oldActive, oldReady := *escapeOnly, moviePlaybackActive_714A54, legacy.ClientRenderReady_69D774()
	t.Cleanup(func() {
		*escapeOnly, moviePlaybackActive_714A54 = oldMode, oldActive
		legacy.SetClientRenderReady_69D774(oldReady)
	})
	moviePlaybackActive_714A54 = true
	legacy.SetClientRenderReady_69D774(1)
	for _, test := range []struct {
		name                            string
		event                           seat.InputEvent
		inRegularMode, inEscapeOnlyMode bool
	}{
		{"Escape pressed", &seat.KeyboardEvent{Key: keybind.KeyEsc, Pressed: true}, true, true},
		{"Escape released", &seat.KeyboardEvent{Key: keybind.KeyEsc}, false, false},
		{"Space pressed", &seat.KeyboardEvent{Key: keybind.KeySpace, Pressed: true}, true, false},
		{"left pressed", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true}, true, false},
		{"left released", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft}, false, false},
		{"right pressed", &seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true}, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			*escapeOnly = 0
			if got := shouldSkipGameMovieOnInput_445039(test.event); got != test.inRegularMode {
				t.Errorf("regular mode requested skip %t, want %t", got, test.inRegularMode)
			}
			*escapeOnly = 1
			if got := shouldSkipGameMovieOnInput_445039(test.event); got != test.inEscapeOnlyMode {
				t.Errorf("Escape-only mode requested skip %t, want %t", got, test.inEscapeOnlyMode)
			}
		})
	}
	legacy.SetClientRenderReady_69D774(0)
	if shouldSkipGameMovieOnInput_445039(&seat.KeyboardEvent{Key: keybind.KeyEsc, Pressed: true}) {
		t.Error("Escape requested a skip before the renderer was ready")
	}
}
