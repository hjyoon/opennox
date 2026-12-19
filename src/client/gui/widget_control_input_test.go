package gui

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
)

func TestControlLegacyKeyStateAndNotification(t *testing.T) {
	for _, tc := range []struct {
		name string
		proc WindowFunc
		want []uint32
	}{
		{"button", HandleButtonInput_4A7F50, []uint32{4, 4, 4, 0}},
		{"checkbox", checkboxInputProc_4A8C00, []uint32{0, 0, 4, 4}},
		{"radio", handleRadioButtonInput_4A84E0, []uint32{0, 0, 4, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := New(nil)
			defer func() { g.DestroyAll(); g.alloc.Free() }()
			parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
			win := g.NewWindowRaw(parent, StatusEnabled, 0, 0, 20, 20, nil)
			win.DrawData().Window = parent
			var activations int
			parent.SetMessageProc(func(_ *Window, event WindowEvent) WindowEventResp {
				if event.EventCode() != EventControlActivated {
					return nil
				}
				activations++
				control, value := event.EventArgsC()
				pointerEvent, ok := event.(interface{ EventArg1Pointer() unsafe.Pointer })
				if !ok || pointerEvent.EventArg1Pointer() != win.C() || control != uintptr(win.C()) || value != 0 {
					t.Errorf("activation lost its control pointer or key payload: %T (%#x, %#x)", event, control, value)
				}
				return nil
			})
			for i, state := range []uintptr{0, 0x80000002, KeyPressWord, KeyReleaseWord} {
				event := AsWindowEvent(EventKeyPress, uintptr(keybind.KeyEnter), state)
				if _, word := event.EventArgsC(); word != state {
					t.Errorf("decoded key state = %#x, want %#x", word, state)
				}
				if !EventRespBool(tc.proc(win, event)) || win.DrawData().StateFlags != tc.want[i] {
					t.Errorf("state after key word %#x = %#x, want %#x", state, win.DrawData().StateFlags, tc.want[i])
				}
			}
			if activations != 1 {
				t.Errorf("received %d activations, want 1", activations)
			}
		})
	}
}

func TestControlInputAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_CONTROL_INPUT")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_CONTROL_INPUT to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind            string
		Event           int
		Words           [2]uint32
		Initial         uint32
		Tracked, Mutate bool
		Result          int
		States          [3]uint32
		Calls           [][5]uint32
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE control input fixture")
	}
	procs := map[string]WindowFunc{
		"button":   HandleButtonInput_4A7F50,
		"checkbox": checkboxInputProc_4A8C00,
		"radio":    handleRadioButtonInput_4A84E0,
	}
	g := New(nil)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	other := g.NewWindowRaw(parent, StatusEnabled, 0, 0, 20, 20, nil)
	sibling := g.NewWindowRaw(parent, StatusEnabled, 0, 0, 20, 20, nil)
	win := g.NewWindowRaw(parent, StatusEnabled, 0, 0, 20, 20, nil)
	win.DrawData().Window = owner
	sibling.DrawData().SetGroup(9)
	other.DrawData().SetGroup(10)
	states := func() [3]uint32 {
		return [3]uint32{win.DrawData().StateFlags, sibling.DrawData().StateFlags, other.DrawData().StateFlags}
	}
	var calls [][5]uint32
	var mutate bool
	record := func(event int, value uint32) {
		state := states()
		calls = append(calls, [5]uint32{uint32(event), value, state[0], state[1], state[2]})
	}
	win.SetMessageProc(func(_ *Window, event WindowEvent) WindowEventResp {
		if event.EventCode() == EventWindowFocus {
			word, _ := event.EventArgsC()
			record(EventWindowFocus, uint32(word))
			return RawEventResp(1)
		}
		return nil
	})
	owner.SetMessageProc(func(_ *Window, event WindowEvent) WindowEventResp {
		switch code := event.EventCode(); code {
		case EventControlHeld, EventControlMouseEnter, EventControlMouseLeave, EventControlActivated:
			control, value := event.EventArgsC()
			if control != uintptr(win.C()) {
				t.Fatalf("control notification %#x sent pointer %#x, want %p", code, control, win)
			}
			record(code, uint32(value))
			if mutate && (code == EventControlMouseLeave || code == EventControlActivated) {
				win.DrawData().StateFlags |= 0x204
				win.DrawData().SetGroup(10)
			}
		}
		return nil
	})
	differences := 0
	for _, tc := range cases {
		proc := procs[tc.Kind]
		if proc == nil {
			t.Fatalf("unknown GAME.EXE control %q", tc.Kind)
		}
		g.focused = nil
		calls = calls[:0]
		mutate = tc.Mutate
		win.DrawData().SetGroup(9)
		win.DrawData().Style = 0
		if tc.Tracked {
			win.DrawData().Style = StyleMouseTrack
		}
		win.DrawData().StateFlags = tc.Initial
		sibling.DrawData().StateFlags = 0x406
		other.DrawData().StateFlags = 0x804
		event := AsWindowEvent(tc.Event, uintptr(tc.Words[0]), uintptr(tc.Words[1]))
		got := EventRespInt(proc(win, event))
		if got != tc.Result || states() != tc.States || !slices.Equal(calls, tc.Calls) {
			differences++
			if differences <= 8 {
				t.Logf("%s event %d words %x initial %#x tracked %t mutate %t: got %d %x %x, GAME.EXE %d %x %x",
					tc.Kind, tc.Event, tc.Words, tc.Initial, tc.Tracked, tc.Mutate, got, states(), calls,
					tc.Result, tc.States, tc.Calls)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d control input cases differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d control input cases", len(cases))
}
