package input

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"reflect"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestKeyboardPollIgnoresNonScanCodes(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.inputTick_699148 = 10
	var callbacks []keybind.Key
	h.OnKeyPress(func(key keybind.Key) {
		callbacks = append(callbacks, key)
	})
	st.QueueInput(&seat.KeyboardEvent{Key: 0xFF, Pressed: true})
	if h.PollPendingControls() {
		t.Fatal("the DirectInput retry marker counted as pending keyboard input")
	}
	st.QueueInput(
		&seat.KeyboardEvent{Key: 0, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true},
		&seat.KeyboardEvent{Key: 0x100, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeyLeftMouse, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeyA},
		&seat.KeyboardEvent{Key: keybind.KeyTab, Pressed: true},
	)
	h.Tick()
	if want := []keybind.Key{keybind.KeyA, keybind.KeyA, keybind.KeyTab}; !reflect.DeepEqual(h.KeyboardKeys(), want) {
		t.Fatalf("keyboard events = %v, want %v", h.KeyboardKeys(), want)
	}
	if h.IsPressed(keybind.KeyA) || !h.KeyPressedThisTick(keybind.KeyA) || !h.IsPressed(keybind.KeyTab) {
		t.Fatal("invalid input interrupted the ordinary press and release sequence")
	}
	if want := []keybind.Key{keybind.KeyA}; !reflect.DeepEqual(callbacks, want) {
		t.Fatalf("keypress callbacks = %v, want %v", callbacks, want)
	}
	for _, k := range []keybind.Key{0x100, keybind.KeyLeftMouse} {
		h.SetKeyFlag(k, true)
		if h.GetKeyFlag(k) || h.IsPressed(k) || h.IsReleased(k) {
			t.Fatalf("invalid scan code %#x entered the keyboard state table", k)
		}
	}
	if h.nextEventSequence != 3 || h.lastInputActivityTick_69914C != 10 {
		t.Fatalf("arrival sequence %d or activity tick %d includes invalid input", h.nextEventSequence, h.lastInputActivityTick_69914C)
	}
}

func TestKeyboardPollOriginal(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_KEYBOARD_POLL")
	if path == "" {
		t.Skip("set NOX_ORIGINAL_KEYBOARD_POLL to compare against GAME.EXE")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		Tick     uint32
		Focus    bool
		Raw      [][3]int
		Seed     [][4]uint32
		Activity bool
		Events   [][4]uint32
		Bank     [][3]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE keyboard polling fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			h := New(slog.Default(), st, tc.Focus, 0)
			h.inputTick_699148 = uint(tc.Tick)
			const idleTick = 0xB1EEB1EE
			h.lastInputActivityTick_69914C = idleTick
			for _, row := range tc.Seed {
				h.k.keyStateByCode_6950B0[keybind.Key(row[0])] = noxKeyState{state: byte(row[1]), suppressed: row[2] != 0, repeatTick: row[3]}
			}
			for _, row := range tc.Raw {
				if row[0] == -1 {
					// The DirectInput device was reacquired. SDL delivers no key event.
					continue
				}
				h.nextEventSequence = uint(row[2])
				h.InputEvent(&seat.KeyboardEvent{Key: keybind.Key(row[0]), Pressed: row[1] != 0})
			}
			h.Tick()
			keys := h.KeyboardKeys()
			if len(keys) != len(tc.Events) {
				t.Fatalf("polled %d events, GAME.EXE %d", len(keys), len(tc.Events))
			}
			for i, want := range tc.Events {
				ev := h.k.polledKeyEvents_6948B0[i]
				if keys[i] != keybind.Key(want[0]) || ev.state != byte(want[1]) ||
					ev.suppressed != (want[2] != 0) || ev.eventSequence != want[3] {
					t.Fatalf("event %d = %+v, GAME.EXE %v", i, ev, want)
				}
			}
			for i, row := range tc.Bank {
				want := noxKeyState{state: byte(row[0]), suppressed: row[1] != 0, repeatTick: row[2]}
				if got := h.k.keyStateByCode_6950B0[keybind.Key(i)]; got != want {
					t.Fatalf("scan code %#x = %+v, GAME.EXE %+v", i, got, want)
				}
			}
			wantTick := uint(idleTick)
			if tc.Activity {
				wantTick = uint(tc.Tick)
			}
			if h.lastInputActivityTick_69914C != wantTick {
				t.Fatalf("activity timestamp = %#x, GAME.EXE %#x", h.lastInputActivityTick_69914C, wantTick)
			}
		})
	}
}
