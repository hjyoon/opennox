package input

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestPlatformInputPollClose4453A0(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	closed := 0
	h.OnQuit(func() { closed++ })
	st.QueueInput(seat.WindowUnfocused, seat.WindowFocused)
	h.PollPlatformInputEvents_4453A0()
	if closed != 0 {
		t.Fatal("focus changes triggered a quit")
	}
	st.QueueInput(seat.WindowClosed)
	if closed != 0 {
		t.Fatal("quit delivered before polling")
	}
	h.PollPlatformInputEvents_4453A0()
	if closed != 1 {
		t.Fatalf("close processed %d times", closed)
	}
	h.PollPlatformInputEvents_4453A0()
	if closed != 1 {
		t.Fatal("empty poll repeated the quit")
	}
}

func TestWindowFocusControlsInput(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetWinSize(image.Rect(0, 0, 640, 480))
	h.SetDrawWinSize(image.Pt(640, 480))
	fullscreen := 0
	h.OnToggleFullScreen(func() { fullscreen++ })
	st.QueueInput(&seat.MouseMoveEvent{Pos: image.Pt(40, 50)})
	h.Tick()
	before := h.GetMousePos()

	st.QueueInput(
		seat.WindowUnfocused,
		&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: true},
		&seat.MouseMoveEvent{Pos: image.Pt(90, 110)},
		&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
	)
	h.Tick()
	if !h.IsPressed(keybind.KeyLAlt) || !h.GetKeyFlag(keybind.KeyLAlt) || h.KeyPressedThisTick(keybind.KeyLAlt) {
		t.Fatal("a key delivered without window focus must be recorded as suppressed")
	}
	if h.GetMousePos() != before || h.IsMousePressed(seat.MouseButtonRight) {
		t.Fatal("pointer input changed gameplay state without window focus")
	}
	st.QueueInput(&seat.KeyboardEvent{Key: keybind.KeyEnter, Pressed: true})
	h.Tick()
	if fullscreen != 0 || !h.GetKeyFlag(keybind.KeyEnter) {
		t.Fatal("Alt+Enter bypassed input suppression without window focus")
	}
	for range 12 {
		h.Tick()
		if len(h.KeyboardKeys()) != 0 {
			t.Fatal("a held key repeated without window focus")
		}
	}

	st.QueueInput(&seat.KeyboardEvent{Key: keybind.KeyLAlt}, &seat.KeyboardEvent{Key: keybind.KeyEnter})
	h.Tick()
	st.QueueInput(
		seat.WindowFocused,
		&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true},
		&seat.MouseMoveEvent{Pos: image.Pt(140, 160)},
		&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
	)
	h.Tick()
	if !h.KeyPressedThisTick(keybind.KeyA) || h.GetMousePos() != image.Pt(140, 160) || !h.IsMousePressed(seat.MouseButtonRight) {
		t.Fatal("first focused input was not applied")
	}
}

func TestWindowInputFocusOriginal(t *testing.T) {
	fixture := os.Getenv("NOX_ORIGINAL_INPUT_FOCUS")
	if fixture == "" {
		t.Skip("set NOX_ORIGINAL_INPUT_FOCUS to compare against GAME.EXE")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name        string
		InitialLost bool
		Activation  []int
		Steps       []struct {
			FocusLost bool
			Events    [][3]uint32
			A, B      uint32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE window focus fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			var h *Handler
			// The client calls the original input reset callback before marking a focus loss.
			st.OnInput(func(ev seat.InputEvent) {
				if ev == seat.WindowUnfocused && !h.k.focusLost {
					h.Reset()
				}
			})
			h = New(slog.Default(), st, tc.InitialLost, 0)
			h.inputTick_699148 = 121
			st.QueueInput(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
			h.Tick()
			for i, activation := range tc.Activation {
				event := seat.WindowFocused
				if activation == 0 {
					event = seat.WindowUnfocused
				}
				h.inputTick_699148 = uint(121 + (i+1)*15)
				st.QueueInput(event, &seat.KeyboardEvent{Key: keybind.KeyB, Pressed: true})
				h.Tick()
				want := tc.Steps[i]
				if h.k.focusLost != want.FocusLost || h.m.focusLost != want.FocusLost {
					t.Fatalf("step %d focus lost = %v/%v, GAME.EXE %v", i, h.k.focusLost, h.m.focusLost, want.FocusLost)
				}
				var keys []keybind.Key
				for j, row := range want.Events {
					keys = append(keys, keybind.Key(row[0]))
					ev := h.k.polledKeyEvents_6948B0[j]
					if ev.state != byte(row[1]) || ev.suppressed != (row[2] != 0) {
						t.Fatalf("step %d event %d = %+v, GAME.EXE %v", i, j, ev, row)
					}
				}
				if !slices.Equal(h.KeyboardKeys(), keys) {
					t.Fatalf("step %d keys = %v, GAME.EXE %v", i, h.KeyboardKeys(), keys)
				}
				for key, packed := range map[keybind.Key]uint32{keybind.KeyA: want.A, keybind.KeyB: want.B} {
					got := h.k.keyStateByCode_6950B0[key]
					if got.state != byte(packed) || got.suppressed != (packed>>8 != 0) {
						t.Fatalf("step %d scan code %#x = %+v, GAME.EXE state/flag %#04x", i, key, got, packed)
					}
				}
			}
		})
	}
}
