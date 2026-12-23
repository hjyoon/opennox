package gui

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestRemoveListBoxSelectionEntryOriginal4A3090(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name         string
			Rows, Result []uint32
			Remove       int
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_selection_original_4a3090.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original selection compaction cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			const before, after uint32 = 0xabcdef01, 0xf00dbabe
			bank := make([]uint32, len(tc.Rows)+2)
			bank[0], bank[len(bank)-1] = before, after
			end := len(bank) - 1
			copy(bank[1:end], tc.Rows)
			list := ScrollListBoxData{Capacity: uint16(len(tc.Rows)), SelectedIndices: &bank[1]}
			selection := list.SelectionSlots()
			RemoveListBoxSelectionEntry_4A3090(selection, tc.Remove)
			if !slices.Equal(selection, tc.Result) {
				t.Errorf("selection %x, want %x", selection, tc.Result)
			}
			if bank[0] != before || bank[end] != after {
				t.Errorf("neighboring words %#x and %#x changed", bank[0], bank[end])
			}
		})
	}
}
