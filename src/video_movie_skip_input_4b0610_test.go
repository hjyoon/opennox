//go:build !server

package opennox

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/client/seat/headless"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type movieShiftSeat struct {
	seat.Seat
	held bool
}

func (s movieShiftSeat) ShiftHeld() bool { return s.held }

func TestGameMovieStartupAdmission_4B035E(t *testing.T) {
	previousClient, flags, target := noxClient, noxflags.GetEngine(), nox_video_renderTargetFlags
	active, count, complete := moviePlaybackActive_714A54, queuedMovieCount_714A4C, movieCompletionCallback_714A48
	escapeOnly := memmap.PtrUint32(0x5D4594, movieEscapeOnlyOffset_714A50)
	oldMode := *escapeOnly
	t.Cleanup(func() {
		noxClient, nox_video_renderTargetFlags = previousClient, target
		noxflags.ResetEngine()
		noxflags.SetEngine(flags)
		moviePlaybackActive_714A54, queuedMovieCount_714A4C, movieCompletionCallback_714A48 = active, count, complete
		*escapeOnly = oldMode
	})

	c := newWorldBackgroundTestClient(t)
	noxClient = c
	for _, tc := range []struct {
		name   string
		flags  noxflags.EngineFlag
		target int
		held   bool
		skip   bool
	}{
		{name: "normal"},
		{name: "unrelated flags", flags: noxflags.EngineFlag(0x100), target: 0x1020},
		{name: "held Shift", held: true, skip: true},
		{name: "engine safe-mode flag", flags: noxflags.EngineWindowed, skip: true},
		{name: "render target flag", target: 0x110, skip: true},
		{name: "existing no-rendering mode", flags: noxflags.EngineNoRendering, skip: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.Seat = movieShiftSeat{held: tc.held}
			noxflags.ResetEngine()
			noxflags.SetEngine(tc.flags)
			nox_video_renderTargetFlags = tc.target
			if got := c.skipMoviePlaybackAtStart_4B035E(); got != tc.skip {
				t.Fatalf("startup skips = %t, want %t", got, tc.skip)
			}
			if !tc.skip {
				return
			}
			for _, mode := range []bool{false, true} {
				queuedMovieCount_714A4C = 2
				calls := 0
				setMovieCompletionCallback_4B0640(func() {
					calls++
					if moviePlaybackActive_714A54 || queuedMovieCount_714A4C != 0 || *escapeOnly != uint32(bool2int(mode)) {
						t.Error("movie state was not finalized before the completion callback")
					}
				})
				if err := c.DrawGeneral(mode); err != nil {
					t.Fatal(err)
				}
				if calls != 1 {
					t.Fatalf("completion callback ran %d times, want 1", calls)
				}
			}
		})
	}

	noxflags.ResetEngine()
	nox_video_renderTargetFlags = 0
	keys := headless.New(image.Pt(640, 480))
	c.Seat = keys
	c.Inp = input.New(slog.Default(), keys, false, 8)
	for _, key := range []keybind.Key{keybind.KeyLShift, keybind.KeyRShift} {
		keys.QueueInput(&seat.KeyboardEvent{Key: key, Pressed: true})
		c.Inp.Tick()
		if !c.skipMoviePlaybackAtStart_4B035E() {
			t.Errorf("pressed Shift key %v did not skip the movie", key)
		}
		keys.QueueInput(&seat.KeyboardEvent{Key: key, Pressed: false})
		c.Inp.Tick()
		if c.skipMoviePlaybackAtStart_4B035E() {
			t.Errorf("released Shift key %v still skipped the movie", key)
		}
	}
}

func TestGameMovieStartupAdmissionFollowsActiveWindowMode_47FD8F(t *testing.T) {
	flags, target := noxflags.GetEngine(), nox_video_renderTargetFlags
	smallWindow := smallWindowMode_699178
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(flags)
		nox_video_renderTargetFlags = target
		smallWindowMode_699178 = smallWindow
	})
	noxflags.ResetEngine()
	smallWindowMode_699178 = false

	c := newWorldBackgroundTestClient(t)
	screen := headless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = screen.Close() })
	c.Seat = screen
	var err error
	c.Win, err = render.New(screen)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Win.Close)

	nox_video_renderTargetFlags = 0x120 | videoTargetSkipMovies_974840
	c.UpdateFullScreen(-1)
	if c.skipMoviePlaybackAtStart_4B035E() {
		t.Error("fullscreen skipped a movie using the previous windowed target flags")
	}

	nox_video_renderTargetFlags = 0x120
	c.Win.ToggleWindowMode()
	if !c.skipMoviePlaybackAtStart_4B035E() {
		t.Error("windowed mode admitted a movie using the previous fullscreen target flags")
	}

	c.UpdateFullScreen(-2)
	if c.skipMoviePlaybackAtStart_4B035E() {
		t.Error("borderless fullscreen skipped the movie")
	}
	smallWindowMode_699178 = true
	if !c.skipMoviePlaybackAtStart_4B035E() {
		t.Error("small-window mode admitted the movie")
	}
}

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
