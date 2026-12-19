package gui

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func acceptKeyboardFocus(_ *Window, ev WindowEvent) WindowEventResp {
	if ev == WindowFocusGained {
		return RawEventResp(1)
	}
	return nil
}

func TestEntryFieldBackspaceTapWithinOneTick(t *testing.T) {
	f := newEntryTextFixture(t, 6, EntryFieldData{TextCapacity: 32})
	f.poll(&seat.TextInputEvent{Text: "한a"})
	f.poll(
		&seat.KeyboardEvent{Key: keybind.KeyBackspace, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeyBackspace},
	)
	if got := f.text(); got != "한" {
		t.Fatalf("text after a one-tick Backspace tap = %q, want %q", got, "한")
	}
}

func TestKeyboardDispatchKeepsConsumedPressOutOfGameControls(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	inp := input.New(slog.Default(), st, false, 0)
	g.SetInput(inp)
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 1, 1, acceptKeyboardFocus)
	var events []bool
	win.SetInputProc(func(_ *Window, ev WindowEvent) WindowEventResp {
		key, ok := ev.(WindowKeyPress)
		if !ok {
			return nil
		}
		events = append(events, key.Pressed)
		if key.Pressed {
			return RawEventResp(1)
		}
		return nil
	})
	g.Focus(win)
	st.QueueInput(
		&seat.KeyboardEvent{Key: keybind.KeyF9, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeyF9},
	)
	inp.Tick()
	g.ProcessKeys(inp)
	if !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("widget received %v, want press then release", events)
	}
	if inp.KeyPressedThisTick(keybind.KeyF9) {
		t.Fatal("a later release restored a press that the widget had consumed")
	}
}

func TestKeyboardDispatchOriginal(t *testing.T) {
	fixture := os.Getenv("NOX_ORIGINAL_GUI_KEYS")
	if fixture == "" {
		t.Skip("set NOX_ORIGINAL_GUI_KEYS to compare against GAME.EXE")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name        string
		Focused     bool
		DropFocus   bool
		Raw         [][2]uint32
		Responses   [3][2]bool
		Trace       [][4]uint32
		Suppression [][2]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE GUI keyboard fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.DestroyAll)
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			inp := input.New(slog.Default(), st, false, 0)
			g.SetInput(inp)
			var trace [][4]uint32
			dropFocus := tc.DropFocus
			var pass uint32
			var parent *Window
			for i := 2; i >= 0; i-- {
				win := g.NewWindowRaw(parent, StatusEnabled, 0, 0, 1, 1, acceptKeyboardFocus)
				level := i
				win.SetInputProc(func(_ *Window, ev WindowEvent) WindowEventResp {
					key, ok := ev.(WindowKeyPress)
					if !ok {
						return nil
					}
					_, word := key.EventArgsC()
					trace = append(trace, [4]uint32{pass, uint32(level), uint32(key.Key), uint32(word)})
					if dropFocus {
						dropFocus = false
						g.Focus(nil)
					}
					if tc.Responses[level][word-1] {
						return RawEventResp(1)
					}
					return nil
				})
				parent = win
			}
			if tc.Focused {
				g.Focus(parent)
			}
			for _, row := range tc.Raw {
				st.QueueInput(&seat.KeyboardEvent{Key: keybind.Key(row[0]), Pressed: row[1] != 0})
			}
			inp.Tick()
			for pass = 0; pass < 2; pass++ {
				g.ProcessKeys(inp)
			}
			if !slices.Equal(trace, tc.Trace) {
				t.Fatalf("dispatch trace = %v, GAME.EXE %v", trace, tc.Trace)
			}
			for _, result := range tc.Suppression {
				if got := inp.GetKeyFlag(keybind.Key(result[0])); got != (result[1] != 0) {
					t.Fatalf("scan code %#x suppressed = %v, GAME.EXE %d", result[0], got, result[1])
				}
			}
		})
	}
}
