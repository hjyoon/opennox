package gui

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

func TestNativeCaptionEventRetainsBuffer(t *testing.T) {
	raw := [...]uint16{'N', 'o', 'x', 0}
	event := AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&raw[0]), 17).(*StaticTextSetText)
	if event.Str != "" {
		t.Errorf("event copied the native text before delivery: %q", event.Str)
	}
	if addr, detail := event.EventArgsC(); addr != uintptr(unsafe.Pointer(&raw[0])) || detail != 17 {
		t.Fatalf("caption words = %#x %#x, want original buffer and detail 17", addr, detail)
	}
	raw[0] = 'B'
	if got := event.Text(); got != "Box" {
		t.Fatalf("native caption = %q, want live buffer %q", got, "Box")
	}
}

func TestControlCaptionsAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_CONTROL_CAPTION")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_CONTROL_CAPTION to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind    string
		Source  []uint16
		Result  int
		Caption [64]uint16
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE caption fixture")
	}
	procs := map[string]WindowFunc{
		"button":   handleButtonFocusAndText_4A9250,
		"checkbox": checkboxMessageProc_4A92C0,
		"radio":    RadioButtonProcPre,
	}
	g := New(nil)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 20, 20, nil)
	for _, tc := range cases {
		proc := procs[tc.Kind]
		if proc == nil || len(tc.Source) == 0 {
			t.Fatalf("invalid GAME.EXE caption fixture for %q", tc.Kind)
		}
		win.SetMessageProc(proc)
		draw := win.DrawData()
		for i := range draw.text {
			draw.text[i] = 0x5555
		}
		event := AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&tc.Source[0]), ^uintptr(0))
		result := EventRespInt(win.DispatchWindowMessage(event))
		if result != tc.Result || draw.text != tc.Caption {
			t.Fatalf("%s %d source units: got %d %x, GAME.EXE %d %x",
				tc.Kind, len(tc.Source), result, draw.text, tc.Result, tc.Caption)
		}
	}
	t.Logf("matched %d native control captions", len(cases))
}
