package gui

import (
	"encoding/json"
	"os"
	"testing"
	"unicode/utf8"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
)

func TestEntryFieldDeleteDoesNotEscapeComposition(t *testing.T) {
	for _, key := range []keybind.Key{keybind.KeyBackspace, keybind.KeyDel} {
		t.Run(key.String(), func(t *testing.T) {
			f := newEntryTextFixture(t, 6, EntryFieldData{TextCapacity: 32})
			f.poll(&seat.TextInputEvent{Text: "한a"}, &seat.TextEditEvent{Text: "ㄴ"})
			f.win.DispatchInputEvent(WindowKeyPress{Key: key, Pressed: true})
			if got := f.text(); got != "한a" {
				t.Fatalf("deletion during composition changed committed text to %q", got)
			}
			// SDL can clear the preview after key-down but before the GUI polls.
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: true}, &seat.TextEditEvent{})
			f.poll(&seat.KeyboardEvent{Key: key})
			if got := f.text(); got != "한a" || f.inp.GetTextEditBuf() != "" {
				t.Fatalf("composition-ending deletion left committed text %q and preview %q", got, f.inp.GetTextEditBuf())
			}
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
			if got := f.text(); got != "한" {
				t.Fatalf("deletion after composition ended left %q", got)
			}
		})
	}
}

func TestEntryFieldDeleteOriginal(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_ENTRY_DELETE")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_ENTRY_DELETE to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		Language int
		Key      keybind.Key
		Pressed  bool
		Text     string
		Preedit  string
		Handled  bool
		Result   string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE entry deletion fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			f := newEntryTextFixture(t, tc.Language, EntryFieldData{TextCapacity: 64})
			SetEntryFieldValue(f.win, tc.Text)
			f.poll(&seat.TextEditEvent{Text: tc.Preedit})
			want := tc.Result
			if (tc.Language == 6 || tc.Language == 8) && tc.Key == keybind.KeyDel &&
				tc.Pressed && tc.Preedit == "" && tc.Text != "" {
				if tc.Result != tc.Text {
					t.Fatalf("GAME.EXE did not route Delete to the IME: %q", tc.Result)
				}
				_, size := utf8.DecodeLastRuneInString(tc.Text)
				want = tc.Text[:len(tc.Text)-size]
			}
			ev := WindowKeyPress{Key: tc.Key, Pressed: tc.Pressed}
			if got := EventRespBool(f.win.DispatchInputEvent(ev)); got != tc.Handled {
				t.Fatalf("handled = %t, GAME.EXE %t", got, tc.Handled)
			}
			if got := f.text(); got != want {
				t.Fatalf("text = %q, want %q (GAME.EXE %q)", got, want, tc.Result)
			}
		})
	}
}
