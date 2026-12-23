package gui

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestControlFocusForwardsNativeWords(t *testing.T) {
	g := New(nil)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 50, 50, nil)
	win := NewButtonRaw(g, owner, StatusEnabled, 0, 0, 10, 10, &WindowData{Window: owner})
	const id = 0x80000002
	win.SetID(id)
	var events [][2]uintptr
	owner.SetMessageProc(func(_ *Window, e WindowEvent) WindowEventResp {
		if e.EventCode() == EventControlFocusChanged {
			focusWord, idWord := e.EventArgsC()
			events = append(events, [2]uintptr{focusWord, idWord})
		}
		return nil
	})
	win.DispatchWindowMessage(AsWindowEvent(EventWindowFocus, 0xffffffff, 0))
	win.Focus()
	win.Destroy()
	if want := [][2]uintptr{{0xffffffff, id}, {1, id}, {0, id}}; !slices.Equal(events, want) {
		t.Fatalf("focus notifications = %x, want %x", events, want)
	}
}

func TestControlFocusAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_CONTROL_FOCUS")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_CONTROL_FOCUS to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind    string
		Words   [2]uintptr
		Initial uint32
		Result  int
		State   uint32
		Calls   [][4]uintptr
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE control focus fixture")
	}
	type control struct {
		proc WindowFunc
		data WidgetData
	}
	controls := map[string]control{
		"button":            {proc: handleButtonFocusAndText_4A9250},
		"checkbox":          {proc: checkboxMessageProc_4A92C0},
		"radio":             {proc: RadioButtonProcPre},
		"entry":             {EntryFieldProcPre, &EntryFieldData{}},
		"list":              {handleListBoxWindowMessage_4A30D0, &ScrollListBoxData{}},
		"slider-horizontal": {sliderWindowMessageFunc_4B5010(false), &SliderData{}},
		"slider-vertical":   {sliderWindowMessageFunc_4B5010(true), &SliderData{}},
	}
	g := New(nil)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 50, 50, nil)
	win := g.NewWindowRaw(owner, StatusEnabled, 0, 0, 10, 10, nil)
	win.DrawData().Window = owner
	var calls [][4]uintptr
	owner.SetMessageProc(func(_ *Window, e WindowEvent) WindowEventResp {
		focusWord, idWord := e.EventArgsC()
		calls = append(calls, [4]uintptr{uintptr(e.EventCode()), focusWord, idWord, uintptr(win.DrawData().StateFlags)})
		return nil
	})
	differences := 0
	for _, tc := range cases {
		ctl, ok := controls[tc.Kind]
		if !ok {
			t.Fatalf("unknown GAME.EXE control %q", tc.Kind)
		}
		win.WidgetData = nil
		if ctl.data != nil {
			win.WidgetData = ctl.data.CWidgetData()
		}
		win.SetID(uint(tc.Words[1]))
		win.DrawData().StateFlags = tc.Initial
		calls = calls[:0]
		event := AsWindowEvent(EventWindowFocus, tc.Words[0], 0)
		got := EventRespInt(ctl.proc(win, event))
		if got != tc.Result || win.DrawData().StateFlags != tc.State || !slices.Equal(calls, tc.Calls) {
			differences++
			if differences <= 5 {
				t.Logf("%s focus %#x id %#x state %#x: got %d %#x %x, GAME.EXE %d %#x %x",
					tc.Kind, tc.Words[0], tc.Words[1], tc.Initial, got, win.DrawData().StateFlags, calls,
					tc.Result, tc.State, tc.Calls)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d control focus cases differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d control focus cases", len(cases))
}
