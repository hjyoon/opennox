package gui

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
)

func TestEntryFieldKeepsOpenNoxAltAccentInput(t *testing.T) {
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 32, AlphanumericOnly: 1})
	f.poll(&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: true})
	f.poll(&seat.KeyboardEvent{Key: keybind.KeyQ, Pressed: true})
	if got := EntryFieldValue(f.win); got != "é" {
		t.Fatalf("OpenNox Alt+Q left %q, want é", got)
	}
}

func TestEntryFieldLegacyKeyFiltersAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_ENTRY_FILTER")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_ENTRY_FILTER to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Language      int
		Mode          int
		Scan          keybind.Key
		Char          uint16
		Digits, Alpha uint32
		Handled       bool
		Result        string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE entry filter fixture")
	}
	// Each layout and modifier combination has a stable keyboard state.
	fixtures := make(map[[2]int]entryTextFixture)
	for _, tc := range cases {
		key := [2]int{tc.Language, tc.Mode}
		f, ok := fixtures[key]
		if !ok {
			f = newEntryTextFixture(t, tc.Language, EntryFieldData{TextCapacity: 64})
			switch tc.Mode {
			case 1:
				f.poll(&seat.KeyboardEvent{Key: keybind.KeyLShift, Pressed: true})
			case 2:
				f.poll(&seat.KeyboardEvent{Key: keybind.KeyRAlt, Pressed: true})
			}
			fixtures[key] = f
		}
		SetEntryFieldValue(f.win, "")
		d := entryFieldData(f.win)
		d.DigitsOnly, d.AlphanumericOnly = tc.Digits, tc.Alpha
		ev := WindowKeyPress{Key: tc.Scan, Pressed: true}
		handled := EventRespBool(f.win.DispatchInputEvent(ev))
		if tc.Language == 6 || tc.Language == 8 {
			// The PE takes restricted fields down the scan-code path at
			// 00487E91. SDL delivers a separate commit even for these fields.
			// Check both the intentionally silent key and the final text.
			if got := EntryFieldValue(f.win); got != "" {
				t.Fatalf("language %d scan %#x appended %q before commit", tc.Language, tc.Scan, got)
			}
			if ch := f.inp.KeyToWChar(tc.Scan); ch != tc.Char {
				t.Fatalf("language %d scan %#x mapped to %q, GAME.EXE %q", tc.Language, tc.Scan, rune(ch), rune(tc.Char))
			}
			if tc.Char != 0 {
				f.poll(&seat.TextInputEvent{Text: string(rune(tc.Char))})
			}
		}
		if got := EntryFieldValue(f.win); got != tc.Result || handled != tc.Handled {
			t.Errorf("language %d mode %d scan %#x (%q), digits %d alpha %d: text %q handled %t, GAME.EXE %q %t",
				tc.Language, tc.Mode, uint16(tc.Scan), rune(tc.Char), tc.Digits, tc.Alpha, got, handled, tc.Result, tc.Handled)
		}
	}
}
