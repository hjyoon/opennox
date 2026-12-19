package input

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

type capsLockTestSeat struct {
	*seatheadless.Seat
	capsLock bool
}

func (s capsLockTestSeat) CapsLockActive() bool { return s.capsLock }

func TestCapsLockFollowsSeatAndSurvivesLanguageSwitch(t *testing.T) {
	for _, tc := range []struct {
		name     string
		capsLock bool
		want     uint16
	}{
		{"off", false, 'a'},
		{"on", true, 'A'},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			h := New(slog.Default(), capsLockTestSeat{Seat: st, capsLock: tc.capsLock}, false, 0)
			if got := h.KeyToWChar(keybind.KeyA); got != tc.want {
				t.Errorf("initial A key = %q, want %q", rune(got), rune(tc.want))
			}
			st.QueueInput(&seat.KeyboardEvent{Key: keybind.KeyLShift, Pressed: true})
			h.Tick()
			h.SetLanguage(6)
			st.QueueInput(&seat.KeyboardEvent{Key: keybind.KeyLShift})
			h.Tick()
			if got := h.KeyToWChar(keybind.KeyA); got != tc.want {
				t.Errorf("A key after switching language while holding Shift = %q, want %q", rune(got), rune(tc.want))
			}
			h.SetLanguage(0)
			if got := h.KeyToWChar(keybind.KeyA); got != tc.want {
				t.Errorf("A key after switching language back = %q, want %q", rune(got), rune(tc.want))
			}
		})
	}
}

func TestCapsLockPollingAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_CAPS_LOCK")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_CAPS_LOCK to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		OSWord            uint16
		InitialPressed    bool
		InitialSuppressed int
		InitialCaps       bool
		Steps             []struct {
			Focus  bool
			Events [][2]int
			Caps   bool
			Char   uint16
		}
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE Caps Lock fixture")
	}
	for i, tc := range cases {
		st := seatheadless.New(image.Pt(640, 480))
		h := New(slog.Default(), capsLockTestSeat{Seat: st, capsLock: tc.OSWord&1 != 0}, false, 0)
		if got := h.KeyToWChar(keybind.KeyA) == 'A'; got != tc.InitialCaps {
			t.Errorf("trace %d OS state %#x: initial Caps Lock = %t, GAME.EXE %t",
				i, tc.OSWord, got, tc.InitialCaps)
		}
		if tc.InitialPressed {
			h.k.keyStateByCode_6950B0[keybind.KeyCaps].state = keyPressed
		}
		h.k.SetFlagKey(keybind.KeyCaps, tc.InitialSuppressed != 0)
		for j, step := range tc.Steps {
			h.k.focusLost = step.Focus
			for _, ev := range step.Events {
				st.QueueInput(&seat.KeyboardEvent{Key: keybind.Key(ev[0]), Pressed: ev[1] != 0})
			}
			h.Tick()
			want := step.Char
			if got := h.KeyToWChar(keybind.KeyA); got != want {
				t.Errorf("trace %d batch %d events %v: A key = %q, GAME.EXE %q (Caps Lock %t)",
					i, j, step.Events, rune(got), rune(want), step.Caps)
			}
		}
		_ = st.Close()
	}
}
