package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/server"
)

func TestSelectDialogVariant_40F1D0(t *testing.T) {
	type choice struct {
		Count, Initial, Selected, Next int
	}
	// Indices and random-stream positions captured from GAME.EXE 0040F26E.
	cases := []choice{
		{Count: 0, Initial: 14, Selected: 0, Next: 14},
		{Count: 1, Initial: 14, Selected: 0, Next: 14},
		{Count: 2, Initial: 2047, Selected: 1, Next: 2048},
		{Count: 6, Initial: 0, Selected: 2, Next: 1},
		{Count: 17, Initial: 127, Selected: 5, Next: 128},
		{Count: 255, Initial: 4095, Selected: 116, Next: 0},
	}
	if path := os.Getenv("NOX_ORIGINAL_DIALOG_VARIANT_CHOICE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d original variant-selection cases", len(cases))
	}

	var catalog struct {
		Entries []strman.Entry `json:"entries"`
	}
	for _, count := range []int{0, 1, 2, 3, 4, 6, 17, 128, 255} {
		entry := strman.Entry{ID: strman.ID(fmt.Sprintf("GUIDlg.c:%d", count))}
		for index := range count {
			entry.Vals = append(entry.Vals, strman.Variant{
				Str: fmt.Sprintf("text-%d", index), Str2: fmt.Sprintf("voice-%d", index),
			})
		}
		catalog.Entries = append(catalog.Entries, entry)
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dialog.csf.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.New(nil, nil, sm)
	t.Cleanup(world.Close)
	oldServer := GetServer
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	t.Cleanup(func() { GetServer = oldServer })

	other := world.Rand.Other.Index()
	for _, tc := range cases {
		world.Rand.Logic.Reset(tc.Initial)
		id := strman.ID(fmt.Sprint(tc.Count))
		got, found := SelectDialogVariant_40F1D0(id, `C:\NoxPost\src\client\Gui\GUIDlg.c`)
		wantText := fmt.Sprintf("text-%d", tc.Selected)
		wantVoice := fmt.Sprintf("voice-%d", tc.Selected)
		if tc.Count == 0 {
			wantText, wantVoice = "MISSING:'GUIDlg.c:0'", ""
		}
		if got.Str != wantText || got.Str2 != wantVoice || found != (tc.Count != 0) {
			t.Errorf("count %d, initial RNG %d: variant = (%q, %q, %t), want (%q, %q, %t)",
				tc.Count, tc.Initial, got.Str, got.Str2, found, wantText, wantVoice, tc.Count != 0)
		}
		if next := world.Rand.Logic.Index(); next != tc.Next {
			t.Errorf("count %d, initial RNG %d: next RNG = %d, want %d", tc.Count, tc.Initial, next, tc.Next)
		}
	}
	if next := world.Rand.Other.Index(); next != other {
		t.Errorf("other RNG advanced from %d to %d", other, next)
	}
}
