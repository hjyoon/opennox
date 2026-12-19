package input

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/client/keybind"
)

func TestScanCodeTextLayoutAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_KEY_LAYOUT")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_KEY_LAYOUT to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Language   int
		AltGrScan  keybind.Key
		Table      [][3]uint16
		Translated [][]uint16
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 10 {
		t.Fatalf("fixture has %d layouts, want 10", len(cases))
	}
	h := &Handler{k: &keyboardHandler{}}
	for _, tc := range cases {
		h.k.resetKeyStates_430140()
		h.SetLanguage(tc.Language)
		if h.modKey != tc.AltGrScan || len(tc.Table) != keyboardScanCount || len(tc.Translated) != 5 {
			t.Fatalf("language %d: AltGr scan = %#x (GAME.EXE %#x), %d scan codes and %d modifier states",
				tc.Language, h.modKey, tc.AltGrScan, len(tc.Table), len(tc.Translated))
		}
		for scan, want := range tc.Table {
			if got := h.textMap[scan]; got != (scanCodeText{lower: want[0], upper: want[1], altGr: want[2]}) {
				t.Errorf("language %d scan %#x: layout = %+v, GAME.EXE %v", tc.Language, scan, got, want)
			}
		}
		for mode, codes := range tc.Translated {
			if len(codes) != keyboardScanCount {
				t.Fatalf("language %d mode %d: bad translation count %d", tc.Language, mode, len(codes))
			}
			if mode == 4 && tc.AltGrScan == 0 {
				continue
			}
			h.k.resetKeyStates_430140()
			h.k.capsLock = mode == 2 || mode == 3
			if mode == 1 || mode == 3 {
				h.k.keyStateByCode_6950B0[keybind.KeyLShift].state = keyPressed
			}
			if mode == 4 {
				h.k.keyStateByCode_6950B0[tc.AltGrScan].state = keyPressed
			}
			for scan, want := range codes {
				if got := h.KeyToWChar(keybind.Key(scan)); got != want {
					t.Errorf("language %d mode %d scan %#x: character = %#04x, GAME.EXE %#04x",
						tc.Language, mode, scan, got, want)
				}
			}
		}
	}
}

func TestScanCodeTextKeepsAltAccentsAndWideInput(t *testing.T) {
	h := &Handler{k: &keyboardHandler{}}
	h.k.resetKeyStates_430140()
	h.SetLanguage(0)
	h.k.keyStateByCode_6950B0[keybind.KeyLAlt].state = keyPressed
	if got := h.KeyToWChar(keybind.KeyQ); got != 'é' {
		t.Errorf("Alt+Q = %q, want é", rune(got))
	}
	h.k.keyStateByCode_6950B0[keybind.KeyLShift].state = keyPressed
	if got := h.KeyToWChar(keybind.KeyQ); got != 'É' {
		t.Errorf("Alt+Shift+Q = %q, want É", rune(got))
	}
	if got := h.KeyToWChar(keybind.Key('한')); got != '한' {
		t.Errorf("already translated input = %q, want 한", rune(got))
	}
}
